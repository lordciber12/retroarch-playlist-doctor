// Package fix plans and applies playlist repairs. Everything is a dry run unless
// Options.Apply is set; before any write the originals are copied to a backup.
package fix

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/lordciber12/retroarch-playlist-doctor/internal/detect"
	"github.com/lordciber12/retroarch-playlist-doctor/internal/lpl"
	"github.com/lordciber12/retroarch-playlist-doctor/internal/pathx"
	"github.com/lordciber12/retroarch-playlist-doctor/internal/scan"
)

// BackupDirName is the folder (inside the playlist directory by default) holding backups.
const BackupDirName = "playlist-doctor-backups"

type Remap struct{ Old, New string }

type Options struct {
	RemoveDead, Dedupe, ResetMissingCores, RenameThumbs bool
	Remaps                                              []Remap
	Apply, Force                                        bool
	BackupRoot                                          string
	Version                                             string
	Now                                                 func() time.Time
	Running                                             func() (bool, string) // defaults to detect.RetroArchRunning
}

// PlaylistResult describes what happened (or would happen) to one playlist.
type PlaylistResult struct {
	File          string   `json:"file"`
	Error         string   `json:"error,omitempty"`
	EntriesBefore int      `json:"entries_before"`
	EntriesAfter  int      `json:"entries_after"`
	Remapped      int      `json:"remapped"`
	Removed       int      `json:"removed_dead"`
	Deduped       int      `json:"removed_duplicates"`
	CoresReset    int      `json:"cores_reset"`
	ThumbsRenamed int      `json:"thumbnails_renamed"`
	Changed       bool     `json:"changed"`
	Details       []string `json:"details"`

	newData []byte
	path    string
	renames []Rename
}

// Rename is a thumbnail file rename (recorded so restore can undo it).
type Rename struct {
	From string `json:"from"`
	To   string `json:"to"`
}

type Result struct {
	Applied   bool             `json:"applied"`
	BackupDir string           `json:"backup_dir,omitempty"`
	Playlists []PlaylistResult `json:"playlists"`
}

// Run plans the fixes for the given playlist files and, with Apply, writes them.
func Run(files []string, c *scan.Context, o Options) (*Result, error) {
	res := &Result{Playlists: []PlaylistResult{}}
	claimed := map[string]bool{} // thumbnail targets already planned
	for _, f := range files {
		res.Playlists = append(res.Playlists, plan(f, c, o, claimed))
	}
	if !o.Apply {
		return res, nil
	}
	var changed []*PlaylistResult
	for i := range res.Playlists {
		if res.Playlists[i].Changed && res.Playlists[i].Error == "" {
			changed = append(changed, &res.Playlists[i])
		}
	}
	if len(changed) == 0 {
		res.Applied = true
		return res, nil
	}
	if err := checkRunning(o.Force, o.Running); err != nil {
		return res, err
	}
	m := &Manifest{Tool: "playlist-doctor " + o.Version, Created: now(o.Now).Format(time.RFC3339)}
	var paths []string
	for _, p := range changed {
		paths = append(paths, p.path)
		m.Renames = append(m.Renames, p.renames...)
	}
	root := o.BackupRoot
	if root == "" {
		root = filepath.Join(filepath.Dir(paths[0]), BackupDirName)
	}
	dir, err := createBackup(root, paths, m, now(o.Now))
	if err != nil {
		return res, fmt.Errorf("backup failed, nothing was changed: %w", err)
	}
	res.BackupDir = dir
	for _, p := range changed {
		if p.newData == nil {
			continue
		}
		if err := writeVerified(p.path, p.newData, p.EntriesAfter); err != nil {
			return res, fmt.Errorf("writing %s: %w (originals are in %s)", p.path, err, dir)
		}
	}
	for _, p := range changed {
		for _, r := range p.renames {
			if err := os.Rename(r.From, r.To); err != nil {
				return res, fmt.Errorf("renaming thumbnail: %w (originals are in %s)", err, dir)
			}
		}
	}
	c.ResetCache()
	res.Applied = true
	return res, nil
}

func now(f func() time.Time) time.Time {
	if f != nil {
		return f()
	}
	return time.Now()
}

func checkRunning(force bool, f func() (bool, string)) error {
	if force {
		return nil
	}
	if f == nil {
		f = detect.RetroArchRunning
	}
	if running, what := f(); running {
		return fmt.Errorf("RetroArch seems to be running (%s); close it first or use --force", what)
	}
	return nil
}

func plan(file string, c *scan.Context, o Options, claimed map[string]bool) PlaylistResult {
	pr := PlaylistResult{File: filepath.Base(file), path: file, Details: []string{}}
	data, err := os.ReadFile(file)
	if err != nil {
		pr.Error = err.Error()
		return pr
	}
	pl, err := lpl.Parse(data)
	if err != nil {
		pr.Error = err.Error()
		return pr
	}
	pr.EntriesBefore = len(pl.Items)
	// 1. remap content paths (first matching rule wins)
	for _, it := range pl.Items {
		old := lpl.Path(it)
		for _, rm := range o.Remaps {
			if np, ok := pathx.Remap(old, rm.Old, rm.New); ok {
				it.SetString("path", np)
				pr.Remapped++
				pr.Details = append(pr.Details, fmt.Sprintf("remap: %s -> %s", old, np))
				break
			}
		}
	}
	// 2. remove dead / dedupe / reset cores / thumbnails, in item order
	name := pr.File
	seen := map[string]bool{}
	kept := make([]*lpl.Object, 0, len(pl.Items))
	for _, it := range pl.Items {
		label, path := lpl.Label(it), lpl.Path(it)
		if o.RemoveDead {
			if why := c.DeadReason(path); why != "" {
				pr.Removed++
				pr.Details = append(pr.Details, fmt.Sprintf("remove dead: %s (%s)", label, path))
				continue
			}
		}
		if o.Dedupe && path != "" {
			k := scan.DupKey(it)
			if seen[k] {
				pr.Deduped++
				pr.Details = append(pr.Details, fmt.Sprintf("remove duplicate: %s (%s)", label, path))
				continue
			}
			seen[k] = true
		}
		if o.ResetMissingCores && c.CoreMissing(lpl.CorePath(it)) {
			pr.CoresReset++
			pr.Details = append(pr.Details, fmt.Sprintf("reset core: %s (%s)", label, lpl.CorePath(it)))
			it.SetString("core_path", "DETECT")
			if it.Has("core_name") {
				it.SetString("core_name", "DETECT")
			}
		}
		kept = append(kept, it)
	}
	pl.Items = kept
	pr.EntriesAfter = len(kept)
	if o.RenameThumbs {
		sub := &lpl.Playlist{Root: pl.Root, Items: kept}
		rep := scan.Analyze(name, sub, c)
		for _, t := range rep.Thumbs {
			if t.Status != "mismatch" {
				continue
			}
			from, to := filepath.Join(t.Dir, t.Found), filepath.Join(t.Dir, t.Expected)
			if claimed[to] {
				continue
			}
			claimed[to] = true
			pr.renames = append(pr.renames, Rename{from, to})
			pr.ThumbsRenamed++
			pr.Details = append(pr.Details, fmt.Sprintf("rename thumbnail: %s -> %s", from, t.Expected))
		}
	}
	pr.Changed = pr.Remapped+pr.Removed+pr.Deduped+pr.CoresReset+pr.ThumbsRenamed > 0
	if pr.Remapped+pr.Removed+pr.Deduped+pr.CoresReset > 0 {
		out, err := pl.Marshal()
		if err != nil {
			pr.Error = err.Error()
			pr.Changed = false
			return pr
		}
		pr.newData = out
	}
	return pr
}

// writeVerified writes data atomically and checks that the file re-parses with the
// expected number of entries.
func writeVerified(path string, data []byte, wantEntries int) error {
	mode := os.FileMode(0o644)
	if st, err := os.Stat(path); err == nil {
		mode = st.Mode().Perm()
	}
	tmp := path + ".playlist-doctor.tmp"
	if err := os.WriteFile(tmp, data, mode); err != nil {
		return err
	}
	back, err := os.ReadFile(tmp)
	if err == nil {
		var pl *lpl.Playlist
		if pl, err = lpl.Parse(back); err == nil && len(pl.Items) != wantEntries {
			err = errors.New("verification failed: entry count differs")
		}
	}
	if err != nil {
		os.Remove(tmp)
		return fmt.Errorf("verification of written JSON failed: %w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}
