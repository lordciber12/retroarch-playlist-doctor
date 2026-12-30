package scan

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/lordciber12/retroarch-playlist-doctor/internal/lpl"
)

func fakeCtx(files ...string) *Context {
	set := map[string]bool{}
	dirs := map[string][]string{}
	for _, f := range files {
		set[f] = true
		d := filepath.Dir(f)
		dirs[d] = append(dirs[d], filepath.Base(f))
	}
	return &Context{
		RetroDir: "/ra", ThumbsDir: "/thumbs", CoresDir: "/cores",
		Exists: func(p string) bool { return set[p] },
		ListDir: func(d string) ([]string, error) {
			if l, ok := dirs[d]; ok {
				return l, nil
			}
			return nil, errors.New("no such dir")
		},
	}
}

func item(path, label, core string) *lpl.Object {
	o := lpl.NewObject()
	o.SetString("path", path)
	o.SetString("label", label)
	o.SetString("core_path", core)
	o.SetString("db_name", "Sys.lpl")
	return o
}

func TestSanitizeThumbName(t *testing.T) {
	tests := map[string]string{
		"Plain Name":              "Plain Name",
		"Fish & Chips":            "Fish _ Chips",
		"Q*bert: The/Game?":       "Q_bert_ The_Game_",
		"a`b<c>d\\e|f":            "a_b_c_d_e_f",
		"Keep (USA) [!] - 'ok'.1": "Keep (USA) [!] - 'ok'.1",
		"Ünïcode ★":               "Ünïcode ★",
	}
	for in, want := range tests {
		if got := SanitizeThumbName(in); got != want {
			t.Errorf("%q: got %q want %q", in, got, want)
		}
	}
}

func TestDeadPaths(t *testing.T) {
	c := fakeCtx("/roms/a.rom", "/roms/pack.zip", "/ra/roms/rel.rom")
	pl := lpl.New()
	pl.Items = []*lpl.Object{
		item("/roms/a.rom", "A", "DETECT"),
		item("/roms/missing.rom", "B", "DETECT"),
		item("/roms/pack.zip#inner.rom", "C", "DETECT"),
		item("/roms/nopack.zip#inner.rom", "D", "DETECT"),
		item(`D:\Games\x.rom`, "E", "DETECT"),
		item(":/roms/rel.rom", "F", "DETECT"),
		item("", "G", "DETECT"),
	}
	r := Analyze("Sys.lpl", pl, c)
	got := map[int]string{}
	for _, d := range r.Dead {
		got[d.Index] = d.Reason
	}
	if len(got) != 3 || got[1] == "" || got[3] != "archive not found" || got[4] == "" {
		t.Fatalf("unexpected dead set: %+v", r.Dead)
	}
}

func TestDuplicates(t *testing.T) {
	c := fakeCtx("/r/a.rom", "/r/b.rom")
	pl := lpl.New()
	pl.Items = []*lpl.Object{
		item("/r/a.rom", "A", "DETECT"),
		item("/r/b.rom", "B", "DETECT"),
		item("/r/a.rom", "A again", "DETECT"),
		item("/r/a.rom", "A other core", "/cores/x.so"),
		item("/r/a.rom", "A third", "DETECT"),
	}
	r := Analyze("Sys.lpl", pl, c)
	if len(r.Duplicates) != 1 {
		t.Fatalf("want 1 group, got %+v", r.Duplicates)
	}
	g := r.Duplicates[0]
	if len(g.Indexes) != 3 || g.Indexes[0] != 0 || g.Indexes[1] != 2 || g.Indexes[2] != 4 {
		t.Fatalf("bad group %+v", g)
	}
}

func TestMissingCores(t *testing.T) {
	c := fakeCtx("/r/a.rom", "/cores/ok_libretro.so", "/ra/cores/rel_libretro.so")
	for core, want := range map[string]bool{
		"DETECT": false, "": false, "/cores/ok_libretro.so": false, "/cores/gone_libretro.so": true,
		":/cores/rel_libretro.so": false, "ok_libretro.so": false, "nope_libretro.so": true,
	} {
		if got := c.CoreMissing(core); got != want {
			t.Errorf("%q: got %v want %v", core, got, want)
		}
	}
}

func TestThumbnailMismatchMissingAndOK(t *testing.T) {
	base := "/thumbs/Sys/Named_Boxarts/"
	c := fakeCtx("/r/a.rom",
		base+"Fish _ Chips.png",             // correct
		base+"Zelda - The Test.png",         // mismatch for "Zelda: The Test"
		base+"unrelated.png",                // noise
		"/thumbs/Sys/Named_Snaps/other.png", // snaps dir exists, titles dir does not
	)
	pl := lpl.New()
	pl.Items = []*lpl.Object{
		item("/r/a.rom", "Fish & Chips", "DETECT"),
		item("/r/a.rom", "Zelda: The Test", "/c"),
		item("/r/a.rom", "No Art Game", "/c2"),
	}
	r := Analyze("Sys.lpl", pl, c)
	status := map[string]string{}
	for _, t := range r.Thumbs {
		status[t.Label+"|"+t.Kind] = t.Status
	}
	if status["Fish & Chips|Named_Boxarts"] != "" {
		t.Error("correct thumbnail must not be reported")
	}
	if status["Zelda: The Test|Named_Boxarts"] != "mismatch" || status["No Art Game|Named_Boxarts"] != "missing" {
		t.Errorf("unexpected statuses: %v", status)
	}
	for _, i := range r.Thumbs {
		if i.Label == "Zelda: The Test" && i.Kind == "Named_Boxarts" && (i.Expected != "Zelda_ The Test.png" || i.Found != "Zelda - The Test.png") {
			t.Errorf("bad issue %+v", i)
		}
	}
}

func TestScoreAndFile(t *testing.T) {
	dir := t.TempDir()
	good := filepath.Join(dir, "g.rom")
	os.WriteFile(good, nil, 0o644)
	pl := lpl.New()
	pl.Items = []*lpl.Object{item(good, "G", "DETECT"), item(filepath.Join(dir, "gone.rom"), "X", "DETECT")}
	data, _ := pl.Marshal()
	f := filepath.Join(dir, "Sys.lpl")
	os.WriteFile(f, data, 0o644)
	c := NewContext(dir, "", "")
	r := File(f, c)
	if r.Format != "json" || r.Score != 50 {
		t.Fatalf("got %+v", r)
	}
	os.WriteFile(f, []byte("junk\nlegacy"), 0o644)
	if r := File(f, c); r.Format != "legacy" || r.Score != 0 {
		t.Fatalf("legacy: %+v", r)
	}
	os.WriteFile(f, []byte("{broken"), 0o644)
	if r := File(f, c); r.Format != "unreadable" || r.Error == "" {
		t.Fatalf("broken: %+v", r)
	}
	if r := Analyze("e.lpl", lpl.New(), c); r.Score != 100 {
		t.Fatalf("empty playlist score %d", r.Score)
	}
}
