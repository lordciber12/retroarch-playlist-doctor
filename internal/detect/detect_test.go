package detect

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func paths(cs []Candidate) string {
	var s []string
	for _, c := range cs {
		s = append(s, c.Kind+"="+c.Path)
	}
	return strings.Join(s, "\n")
}

func TestCandidates(t *testing.T) {
	w := paths(Candidates(Env{GOOS: "windows", AppData: `C:\Users\u\AppData\Roaming`}))
	if !strings.Contains(w, `C:\Users\u\AppData\Roaming\RetroArch`) {
		t.Errorf("windows: %s", w)
	}
	l := paths(Candidates(Env{GOOS: "linux", Home: "/home/u"}))
	for _, want := range []string{"/home/u/.config/retroarch", "/home/u/.var/app/org.libretro.RetroArch/config/retroarch", "flatpak=", "snap=/home/u/snap/retroarch"} {
		if !strings.Contains(l, want) {
			t.Errorf("linux missing %q in\n%s", want, l)
		}
	}
	x := Candidates(Env{GOOS: "linux", Home: "/home/u", XDGConfig: "/x"})
	if x[0].Path != "/x/retroarch" {
		t.Errorf("XDG should come first: %v", x)
	}
}

func TestParseCfgAndResolve(t *testing.T) {
	cfg := ParseCfg("# comment\nplaylist_directory = \"~/pl\"\nthumbnails_directory = \"default\"\nlibretro_directory = \":/cores\"\nbad line\nempty = \"\"\n")
	if cfg["playlist_directory"] != "~/pl" || cfg["empty"] != "" {
		t.Fatalf("%v", cfg)
	}
	root := filepath.FromSlash("/ra")
	if got := ResolveDir(cfg["playlist_directory"], root, "playlists", "/home/u"); got != filepath.FromSlash("/home/u/pl") {
		t.Error(got)
	}
	if got := ResolveDir(cfg["thumbnails_directory"], root, "thumbnails", "/h"); got != filepath.FromSlash("/ra/thumbnails") {
		t.Error(got)
	}
	if got := ResolveDir(cfg["libretro_directory"], root, "cores", "/h"); got != filepath.FromSlash("/ra/cores") {
		t.Error(got)
	}
	if got := ResolveDir(`:\cores`, root, "cores", "/h"); got != filepath.FromSlash("/ra/cores") {
		t.Error(got)
	}
	if got := ResolveDir("", root, "playlists", "/h"); got != filepath.FromSlash("/ra/playlists") {
		t.Error(got)
	}
}

func TestFindAndLoad(t *testing.T) {
	home := t.TempDir()
	flat := filepath.Join(home, ".var", "app", "org.libretro.RetroArch", "config", "retroarch")
	os.MkdirAll(flat, 0o755)
	os.WriteFile(filepath.Join(flat, "retroarch.cfg"), []byte("playlist_directory = \"/custom/lists\"\n"), 0o644)
	d, err := Find("", Env{GOOS: "linux", Home: home})
	if err != nil {
		t.Fatal(err)
	}
	if d.Root != flat || d.Source != "flatpak" || d.Playlists != "/custom/lists" || d.Cores != filepath.Join(flat, "cores") {
		t.Fatalf("%+v", d)
	}
	if _, err := Find("", Env{GOOS: "linux", Home: t.TempDir()}); err == nil {
		t.Error("expected error when nothing is found")
	}
	if d, err := Find(flat, Env{}); err != nil || d.Source != "--dir" {
		t.Errorf("override: %v %v", d, err)
	}
	if _, err := Find(filepath.Join(home, "nope"), Env{}); err == nil {
		t.Error("missing --dir must fail")
	}
}
