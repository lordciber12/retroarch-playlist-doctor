package fix

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"
)

const manifestName = "manifest.json"

// Manifest records what a backup contains so restore can undo the change.
type Manifest struct {
	Tool    string      `json:"tool"`
	Created string      `json:"created"`
	Files   []FileEntry `json:"files"`
	Renames []Rename    `json:"thumbnail_renames,omitempty"`
}

// FileEntry maps an original playlist path to its copy inside the backup.
type FileEntry struct {
	Original string `json:"original"`
	Backup   string `json:"backup"`
}

// createBackup copies files into root/<timestamp>/ and writes the manifest.
func createBackup(root string, files []string, m *Manifest, t time.Time) (string, error) {
	if err := os.MkdirAll(root, 0o755); err != nil {
		return "", err
	}
	base := t.Format("20060102-150405")
	dir := filepath.Join(root, base)
	for n := 2; ; n++ {
		err := os.Mkdir(dir, 0o755)
		if err == nil {
			break
		}
		if !errors.Is(err, os.ErrExist) || n > 1000 {
			return "", err
		}
		dir = filepath.Join(root, fmt.Sprintf("%s-%d", base, n))
	}
	used := map[string]bool{}
	for _, f := range files {
		abs, err := filepath.Abs(f)
		if err != nil {
			return "", err
		}
		name := filepath.Base(abs)
		for n := 2; used[name]; n++ {
			name = fmt.Sprintf("%d-%s", n, filepath.Base(abs))
		}
		used[name] = true
		if err := copyVerified(abs, filepath.Join(dir, name)); err != nil {
			return "", err
		}
		m.Files = append(m.Files, FileEntry{Original: abs, Backup: name})
	}
	data, _ := json.MarshalIndent(m, "", "  ")
	if err := os.WriteFile(filepath.Join(dir, manifestName), data, 0o644); err != nil {
		return "", err
	}
	return dir, nil
}

func copyVerified(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	mode := os.FileMode(0o644)
	if st, err := os.Stat(src); err == nil {
		mode = st.Mode().Perm()
	}
	if err := os.WriteFile(dst, data, mode); err != nil {
		return err
	}
	back, err := os.ReadFile(dst)
	if err != nil {
		return err
	}
	if !bytes.Equal(back, data) {
		return fmt.Errorf("copy of %s does not match the original", src)
	}
	return nil
}

// BackupInfo describes a backup folder.
type BackupInfo struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	Created string `json:"created"`
	Files   int    `json:"files"`
}

// ListBackups returns the backups in root, oldest first.
func ListBackups(root string) ([]BackupInfo, error) {
	ents, err := os.ReadDir(root)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []BackupInfo{}, nil
		}
		return nil, err
	}
	out := []BackupInfo{}
	for _, e := range ents {
		if !e.IsDir() {
			continue
		}
		m, err := readManifest(filepath.Join(root, e.Name()))
		if err != nil {
			continue
		}
		out = append(out, BackupInfo{e.Name(), filepath.Join(root, e.Name()), m.Created, len(m.Files)})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

func readManifest(dir string) (*Manifest, error) {
	data, err := os.ReadFile(filepath.Join(dir, manifestName))
	if err != nil {
		return nil, err
	}
	var m Manifest
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, err
	}
	return &m, nil
}

// RestoreOptions controls Restore.
type RestoreOptions struct {
	Apply, Force bool
	BackupRoot   string // where the safety backup of the current files goes
	Now          func() time.Time
	Running      func() (bool, string)
	Version      string
}

// RestoreResult lists what was (or would be) restored.
type RestoreResult struct {
	Applied   bool     `json:"applied"`
	Backup    string   `json:"backup"`
	SafetyDir string   `json:"safety_backup,omitempty"`
	Restored  []string `json:"restored"`
	Unrenamed []string `json:"thumbnails_renamed_back"`
}

// Restore puts the files of a backup directory back. The current versions are
// first saved to a new backup so the restore itself can be undone.
func Restore(backupDir string, o RestoreOptions) (*RestoreResult, error) {
	m, err := readManifest(backupDir)
	if err != nil {
		return nil, fmt.Errorf("%s is not a valid backup: %w", backupDir, err)
	}
	res := &RestoreResult{Backup: backupDir, Restored: []string{}, Unrenamed: []string{}}
	for _, f := range m.Files {
		if _, err := os.Stat(filepath.Join(backupDir, f.Backup)); err != nil {
			return nil, fmt.Errorf("backup is incomplete: %w", err)
		}
		res.Restored = append(res.Restored, f.Original)
	}
	var undo []Rename
	for _, r := range m.Renames {
		_, errTo := os.Stat(r.To)
		_, errFrom := os.Stat(r.From)
		if errTo == nil && errFrom != nil {
			undo = append(undo, Rename{From: r.To, To: r.From})
			res.Unrenamed = append(res.Unrenamed, r.To+" -> "+filepath.Base(r.From))
		}
	}
	if !o.Apply {
		return res, nil
	}
	if err := checkRunning(o.Force, o.Running); err != nil {
		return res, err
	}
	root := o.BackupRoot
	if root == "" {
		root = filepath.Dir(backupDir)
	}
	var current []string
	for _, f := range m.Files {
		if _, err := os.Stat(f.Original); err == nil {
			current = append(current, f.Original)
		}
	}
	sm := &Manifest{Tool: "playlist-doctor " + o.Version + " (before restore)", Created: now(o.Now).Format(time.RFC3339)}
	if len(current) > 0 {
		dir, err := createBackup(root, current, sm, now(o.Now))
		if err != nil {
			return res, fmt.Errorf("safety backup failed, nothing was changed: %w", err)
		}
		res.SafetyDir = dir
	}
	for _, f := range m.Files {
		src := filepath.Join(backupDir, f.Backup)
		tmp := f.Original + ".playlist-doctor.tmp"
		if err := copyVerified(src, tmp); err != nil {
			os.Remove(tmp)
			return res, err
		}
		if err := os.Rename(tmp, f.Original); err != nil {
			os.Remove(tmp)
			return res, err
		}
	}
	for _, u := range undo {
		if err := os.Rename(u.From, u.To); err != nil {
			return res, err
		}
	}
	res.Applied = true
	return res, nil
}
