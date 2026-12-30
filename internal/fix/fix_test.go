package fix

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lordciber12/retroarch-playlist-doctor/internal/demo"
	"github.com/lordciber12/retroarch-playlist-doctor/internal/lpl"
	"github.com/lordciber12/retroarch-playlist-doctor/internal/scan"
)

func notRunning() (bool, string) { return false, "" }

func setup(t *testing.T) (root string, ctx *scan.Context, files []string) {
	t.Helper()
	root, err := demo.Generate(filepath.Join(t.TempDir(), "ra"))
	if err != nil {
		t.Fatal(err)
	}
	ctx = scan.NewContext(root, filepath.Join(root, "thumbnails"), filepath.Join(root, "cores"))
	files, err = scan.ListPlaylists(filepath.Join(root, "playlists"))
	if err != nil {
		t.Fatal(err)
	}
	return
}

func snapshot(t *testing.T, root string) map[string]string {
	t.Helper()
	m := map[string]string{}
	filepath.Walk(root, func(p string, i os.FileInfo, err error) error {
		if err == nil && !i.IsDir() {
			b, _ := os.ReadFile(p)
			m[p] = string(b)
		}
		return nil
	})
	return m
}

func allOptions(root string) Options {
	return Options{RemoveDead: true, Dedupe: true, ResetMissingCores: true, RenameThumbs: true,
		Remaps:  []Remap{{filepath.Join(root, "old_roms"), filepath.Join(root, "roms")}},
		Running: notRunning, Version: "test", Now: func() time.Time { return time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC) }}
}

func TestDryRunChangesNothing(t *testing.T) {
	root, ctx, files := setup(t)
	before := snapshot(t, root)
	res, err := Run(files, ctx, allOptions(root))
	if err != nil {
		t.Fatal(err)
	}
	if res.Applied || res.BackupDir != "" {
		t.Fatal("dry run must not apply")
	}
	changed := 0
	for _, p := range res.Playlists {
		if p.Changed {
			changed++
		}
	}
	if changed == 0 {
		t.Fatal("expected planned changes")
	}
	after := snapshot(t, root)
	if len(before) != len(after) {
		t.Fatal("file set changed in dry run")
	}
	for k, v := range before {
		if after[k] != v {
			t.Fatalf("%s changed in dry run", k)
		}
	}
}

func TestApplyBackupAndRestore(t *testing.T) {
	root, ctx, files := setup(t)
	before := snapshot(t, root)
	res, err := Run(files, ctx, optApply(allOptions(root)))
	if err != nil {
		t.Fatal(err)
	}
	if !res.Applied || res.BackupDir == "" {
		t.Fatalf("not applied: %+v", res)
	}
	if !strings.Contains(res.BackupDir, "playlist-doctor-backups") || !strings.HasSuffix(res.BackupDir, "20260102-030405") {
		t.Fatalf("unexpected backup dir %s", res.BackupDir)
	}
	// backups hold byte-identical originals
	pl := filepath.Join(root, "playlists")
	b, err := os.ReadFile(filepath.Join(res.BackupDir, "Demo Console One.lpl"))
	if err != nil || string(b) != before[filepath.Join(pl, "Demo Console One.lpl")] {
		t.Fatal("backup does not match original")
	}
	// the fixed playlist is valid, rescans clean and kept the unknown field
	data, _ := os.ReadFile(filepath.Join(pl, "Demo Console One.lpl"))
	parsed, err := lpl.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	r := scan.Analyze("Demo Console One.lpl", parsed, ctx)
	if len(r.Dead)+len(r.Duplicates)+len(r.MissingCores) != 0 {
		t.Fatalf("issues remain: %+v", r)
	}
	for _, th := range r.Thumbs {
		if th.Status == "mismatch" {
			t.Fatalf("thumbnail mismatch remains: %+v", th)
		}
	}
	if !strings.Contains(string(data), "kept by the doctor") {
		t.Error("unknown field lost")
	}
	if _, err := os.Stat(filepath.Join(root, "thumbnails", "Demo Console One", "Named_Boxarts", "Pixel Wizard Quest_ Return of the Cube.png")); err != nil {
		t.Error("thumbnail was not renamed")
	}
	// healthy / unreadable playlists untouched
	for _, n := range []string{"Demo Handheld.lpl", "Broken.lpl", "Legacy Old.lpl"} {
		got, _ := os.ReadFile(filepath.Join(pl, n))
		if string(got) != before[filepath.Join(pl, n)] {
			t.Errorf("%s was modified", n)
		}
	}
	// restore: dry run first, then apply
	rr, err := Restore(res.BackupDir, RestoreOptions{Running: notRunning})
	if err != nil || rr.Applied {
		t.Fatalf("dry-run restore: %v %+v", err, rr)
	}
	d2, _ := os.ReadFile(filepath.Join(pl, "Demo Console One.lpl"))
	if bytes.Equal(d2, []byte(before[filepath.Join(pl, "Demo Console One.lpl")])) {
		t.Fatal("dry-run restore wrote files")
	}
	rr, err = Restore(res.BackupDir, RestoreOptions{Apply: true, Running: notRunning, Version: "test", Now: func() time.Time { return time.Date(2026, 1, 2, 3, 5, 0, 0, time.UTC) }})
	if err != nil || !rr.Applied || rr.SafetyDir == "" {
		t.Fatalf("restore: %v %+v", err, rr)
	}
	for _, n := range []string{"Demo Console One.lpl", "Demo Arcade.lpl"} {
		got, _ := os.ReadFile(filepath.Join(pl, n))
		if string(got) != before[filepath.Join(pl, n)] {
			t.Errorf("%s not restored", n)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "thumbnails", "Demo Console One", "Named_Boxarts", "Pixel Wizard Quest - Return of the Cube.png")); err != nil {
		t.Error("thumbnail rename was not undone")
	}
	infos, _ := ListBackups(filepath.Join(pl, BackupDirName))
	if len(infos) != 2 {
		t.Fatalf("want 2 backups (fix + pre-restore), got %+v", infos)
	}
}

func optApply(o Options) Options { o.Apply = true; return o }

func TestRefusesWhileRetroArchRunning(t *testing.T) {
	root, ctx, files := setup(t)
	before := snapshot(t, root)
	o := optApply(allOptions(root))
	o.Running = func() (bool, string) { return true, "pid 1" }
	if _, err := Run(files, ctx, o); err == nil || !strings.Contains(err.Error(), "running") {
		t.Fatalf("expected refusal, got %v", err)
	}
	after := snapshot(t, root)
	for k, v := range before {
		if after[k] != v {
			t.Fatalf("%s changed", k)
		}
	}
	if len(after) != len(before) {
		t.Fatal("files created despite refusal")
	}
	o.Force = true
	if res, err := Run(files, ctx, o); err != nil || !res.Applied {
		t.Fatalf("--force should proceed: %v", err)
	}
}

func TestOnlyRequestedFixesRun(t *testing.T) {
	root, ctx, files := setup(t)
	res, _ := Run(files, ctx, Options{Dedupe: true, Running: notRunning})
	for _, p := range res.Playlists {
		if p.Removed+p.Remapped+p.CoresReset+p.ThumbsRenamed != 0 {
			t.Fatalf("unrequested fix planned: %+v", p)
		}
	}
	_ = root
}

func TestBackupNameCollisionAndBadRestore(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "a.lpl")
	os.WriteFile(f, []byte("x"), 0o644)
	tm := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	d1, err1 := createBackup(filepath.Join(dir, "b"), []string{f}, &Manifest{}, tm)
	d2, err2 := createBackup(filepath.Join(dir, "b"), []string{f}, &Manifest{}, tm)
	if err1 != nil || err2 != nil || d1 == d2 {
		t.Fatalf("%v %v %s %s", err1, err2, d1, d2)
	}
	if _, err := Restore(dir, RestoreOptions{}); err == nil {
		t.Error("restoring a non-backup must fail")
	}
}
