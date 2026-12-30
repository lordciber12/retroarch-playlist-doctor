package pathx

import "testing"

func TestSplitArchive(t *testing.T) {
	tests := []struct {
		in, c, inner string
		ok           bool
	}{
		{"/r/a.zip#game.rom", "/r/a.zip", "game.rom", true},
		{`D:\r\A.ZIP#dir/game.rom`, `D:\r\A.ZIP`, "dir/game.rom", true},
		{"/r/folder#1/game.rom", "/r/folder#1/game.rom", "", false},
		{"/r/game.rom", "/r/game.rom", "", false},
	}
	for _, tc := range tests {
		c, i, ok := SplitArchive(tc.in)
		if c != tc.c || i != tc.inner || ok != tc.ok {
			t.Errorf("%q: got %q %q %v", tc.in, c, i, ok)
		}
	}
}

func TestIsWindows(t *testing.T) {
	for p, want := range map[string]bool{`C:\a`: true, "c:/a": true, `\\srv\share\a`: true, `a\b`: true, "/a/b": false, "a/b": false, "/a/b\\c": false} {
		if IsWindows(p) != want {
			t.Errorf("%q want %v", p, want)
		}
	}
}

func TestRemap(t *testing.T) {
	tests := []struct {
		name, path, old, new, want string
		ok                         bool
	}{
		{"linux", "/mnt/old/nes/a.nes", "/mnt/old", "/home/u/roms", "/home/u/roms/nes/a.nes", true},
		{"linux trailing slashes", "/mnt/old/nes/a.nes", "/mnt/old/", "/data/", "/data/nes/a.nes", true},
		{"linux component boundary", "/mnt/older/a.nes", "/mnt/old", "/x", "/mnt/older/a.nes", false},
		{"linux case sensitive", "/mnt/Old/a.nes", "/mnt/old", "/x", "/mnt/Old/a.nes", false},
		{"linux root", "/a/b", "/", "/mnt", "/mnt/a/b", true},
		{"linux exact dir", "/mnt/old", "/mnt/old", "/new", "/new", true},
		{"linux archive", "/mnt/old/a.zip#in/x.rom", "/mnt/old", "/new", "/new/a.zip#in/x.rom", true},
		{"windows drive change", `D:\Games\ROMs\SNES\a.sfc`, `D:\Games\ROMs`, `E:\Retro`, `E:\Retro\SNES\a.sfc`, true},
		{"windows case-insensitive", `d:\games\roms\a.sfc`, `D:\Games\ROMs`, `E:\R`, `E:\R\a.sfc`, true},
		{"windows slash mix", `D:/Games/ROMs/a.sfc`, `D:\Games`, `E:\G`, `E:\G\ROMs\a.sfc`, true},
		{"windows drive root", `D:\a\b.rom`, `D:`, `E:`, `E:\a\b.rom`, true},
		{"windows boundary", `D:\GamesX\a.sfc`, `D:\Games`, `E:\G`, `D:\GamesX\a.sfc`, false},
		{"windows archive", `D:\r\a.zip#inner dir/x.rom`, `D:\r`, `E:\q`, `E:\q\a.zip#inner dir/x.rom`, true},
		{"windows unc", `\\nas\share\roms\a.rom`, `\\nas\share`, `Z:\`, `Z:\roms\a.rom`, true},
		{"windows to linux", `D:\Games\ROMs\SNES\a.zip#in.sfc`, `D:\Games\ROMs`, "/home/u/roms", "/home/u/roms/SNES/a.zip#in.sfc", true},
		{"linux to windows", "/mnt/roms/nes/a.nes", "/mnt/roms", `E:\roms`, `E:\roms\nes\a.nes`, true},
		{"no match", "/other/a", "/mnt", "/x", "/other/a", false},
		{"empty old", "/other/a", "", "/x", "/other/a", false},
	}
	for _, tc := range tests {
		got, ok := Remap(tc.path, tc.old, tc.new)
		if got != tc.want || ok != tc.ok {
			t.Errorf("%s: Remap(%q,%q,%q) = %q,%v want %q,%v", tc.name, tc.path, tc.old, tc.new, got, ok, tc.want, tc.ok)
		}
	}
}

func TestNorm(t *testing.T) {
	if Norm(`D:\A\B.rom`) != Norm("d:/a/b.rom") {
		t.Error("windows paths should compare case/separator-insensitively")
	}
	if Norm("/a/B") == Norm("/a/b") {
		t.Error("linux paths are case-sensitive")
	}
}
