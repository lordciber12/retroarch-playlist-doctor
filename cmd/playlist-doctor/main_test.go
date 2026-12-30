package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func exec(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var o, e bytes.Buffer
	code := run(args, &o, &e)
	return code, o.String(), e.String()
}

func demoDir(t *testing.T) string {
	t.Helper()
	d := filepath.Join(t.TempDir(), "ra")
	if code, _, e := exec(t, "demo", "--out", d); code != 0 {
		t.Fatal(e)
	}
	return d
}

func TestScanJSONOutput(t *testing.T) {
	isRunning = func() (bool, string) { return false, "" }
	d := demoDir(t)
	code, out, errs := exec(t, "scan", "--dir", d, "--json")
	if code != 0 {
		t.Fatal(errs)
	}
	var doc struct {
		Tool      string `json:"tool"`
		Playlists []struct {
			File       string           `json:"file"`
			Format     string           `json:"format"`
			Score      int              `json:"score"`
			Dead       []map[string]any `json:"dead_paths"`
			Duplicates []map[string]any `json:"duplicates"`
		} `json:"playlists"`
		Summary map[string]int `json:"summary"`
	}
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatalf("not valid JSON: %v\n%s", err, out)
	}
	if doc.Tool != "playlist-doctor" || len(doc.Playlists) != 5 || doc.Summary["dead_paths"] != 5 || doc.Summary["unreadable"] != 1 || doc.Summary["legacy"] != 1 {
		t.Fatalf("unexpected doc: %+v", doc)
	}
	for _, p := range doc.Playlists {
		if p.Dead == nil || p.Duplicates == nil {
			t.Errorf("%s: empty lists must be [] not null", p.File)
		}
	}
	// --json before the command works too
	if code, out2, _ := exec(t, "--json", "scan", "--dir", d); code != 0 || out2 != out {
		t.Error("global --json differs")
	}
}

func TestScanTextAndVersion(t *testing.T) {
	d := demoDir(t)
	code, out, _ := exec(t, "scan", "--dir", d)
	if code != 0 || !strings.Contains(out, "dead path") || !strings.Contains(out, "legacy") {
		t.Fatalf("%d\n%s", code, out)
	}
	if code, out, _ := exec(t, "version"); code != 0 || !strings.Contains(out, Version) {
		t.Error(out)
	}
}

func TestFixDryRunApplyRestoreCLI(t *testing.T) {
	isRunning = func() (bool, string) { return false, "" }
	d := demoDir(t)
	pl := filepath.Join(d, "playlists", "Demo Arcade.lpl")
	orig, _ := os.ReadFile(pl)
	remap := filepath.Join(d, "old_roms") + "=" + filepath.Join(d, "roms")

	code, out, errs := exec(t, "fix", "--dir", d, "--remap", remap, "--remove-dead", "--json")
	if code != 0 {
		t.Fatal(errs)
	}
	var doc struct {
		DryRun  bool `json:"dry_run"`
		Applied bool `json:"applied"`
	}
	if err := json.Unmarshal([]byte(out), &doc); err != nil || !doc.DryRun || doc.Applied {
		t.Fatalf("%v %s", err, out)
	}
	if now, _ := os.ReadFile(pl); !bytes.Equal(now, orig) {
		t.Fatal("dry run modified file")
	}
	if code, _, _ := exec(t, "fix", "--dir", d, "--apply", "--remap", remap, "--remove-dead"); code != 0 {
		t.Fatal("apply failed")
	}
	if now, _ := os.ReadFile(pl); bytes.Equal(now, orig) {
		t.Fatal("apply did not modify file")
	}
	code, out, _ = exec(t, "restore", "--dir", d, "--list")
	if code != 0 || strings.Contains(out, "no backups") {
		t.Fatalf("list: %s", out)
	}
	if code, _, e := exec(t, "restore", "--dir", d, "--apply"); code != 0 {
		t.Fatal(e)
	}
	if now, _ := os.ReadFile(pl); !bytes.Equal(now, orig) {
		t.Fatal("restore did not bring back the original")
	}
}

func TestUsageErrors(t *testing.T) {
	if code, _, _ := exec(t); code != 2 {
		t.Error("no args should be a usage error")
	}
	if code, _, _ := exec(t, "bogus"); code != 2 {
		t.Error("unknown command")
	}
	d := demoDir(t)
	if code, _, e := exec(t, "fix", "--dir", d); code != 2 || !strings.Contains(e, "nothing to do") {
		t.Errorf("fix without options: %d %s", code, e)
	}
	if code, _, _ := exec(t, "fix", "--dir", d, "--remap", "noequals"); code != 2 {
		t.Error("bad remap")
	}
}
