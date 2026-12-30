// Package demo generates a fake RetroArch directory for trying the tool safely.
// It uses invented game names and creates only empty dummy files.
package demo

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/lordciber12/retroarch-playlist-doctor/internal/lpl"
)

type game struct{ label, file string }

var console = []game{
	{"Captain Nebula Racers", "captain_nebula_racers.rom"},
	{"Turbo Hamster Dash", "turbo_hamster_dash.rom"},
	{"Pixel Wizard Quest: Return of the Cube", "pixel_wizard_quest.rom"},
	{"Mossy Dungeon Tales", "mossy_dungeon_tales.rom"},
	{"Rocket Pogo Heroes", "rocket_pogo_heroes.rom"},
	{"Sunken Arcade Bubbles", "sunken_arcade_bubbles.rom"},
}

// Generate creates the demo tree in out (which must be empty or not exist) and
// returns the absolute path of the RetroArch-like directory.
func Generate(out string) (string, error) {
	root, err := filepath.Abs(out)
	if err != nil {
		return "", err
	}
	if ents, err := os.ReadDir(root); err == nil && len(ents) > 0 {
		return "", fmt.Errorf("%s is not empty; choose a new or empty folder", root)
	} else if err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	ext := ".so"
	if runtime.GOOS == "windows" {
		ext = ".dll"
	}
	roms := filepath.Join(root, "roms")
	oldRoms := filepath.Join(root, "old_roms") // intentionally never created
	cores := filepath.Join(root, "cores")
	goodCore := filepath.Join(cores, "demo_core_libretro"+ext)
	badCore := filepath.Join(cores, "removed_core_libretro"+ext)
	pl := filepath.Join(root, "playlists")
	thumbs := filepath.Join(root, "thumbnails")

	touch := func(p string) error {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		return os.WriteFile(p, nil, 0o644)
	}
	for _, g := range console {
		if err := touch(filepath.Join(roms, "console", g.file)); err != nil {
			return "", err
		}
	}
	for _, f := range []string{
		filepath.Join(roms, "console", "bundle.zip"),
		filepath.Join(roms, "handheld", "tiny_tractor_rally.rom"),
		filepath.Join(roms, "handheld", "glitch_garden.rom"),
		filepath.Join(roms, "arcade", "neon_alley_brawl.rom"),
		filepath.Join(roms, "arcade", "cosmic_pancake_panic.rom"),
		goodCore,
	} {
		if err := touch(f); err != nil {
			return "", err
		}
	}
	// Thumbnails: one correct, one with a name that RetroArch will not find.
	box := filepath.Join(thumbs, "Demo Console One", "Named_Boxarts")
	for _, f := range []string{"Captain Nebula Racers.png", "Pixel Wizard Quest - Return of the Cube.png"} {
		if err := touch(filepath.Join(box, f)); err != nil {
			return "", err
		}
	}

	mk := func(name string, items ...*lpl.Object) error {
		p := lpl.New()
		p.Items = items
		data, err := p.Marshal()
		if err != nil {
			return err
		}
		return writeFile(filepath.Join(pl, name), data)
	}
	item := func(path, label, core, db string) *lpl.Object {
		o := lpl.NewObject()
		o.SetString("path", path)
		o.SetString("label", label)
		cn := "Demo Core"
		if core == "DETECT" {
			cn = "DETECT"
		}
		o.SetString("core_path", core)
		o.SetString("core_name", cn)
		o.SetString("crc32", "00000000|crc")
		o.SetString("db_name", db)
		return o
	}
	db1 := "Demo Console One.lpl"
	var items []*lpl.Object
	for _, g := range console[:4] {
		items = append(items, item(filepath.Join(roms, "console", g.file), g.label, goodCore, db1))
	}
	items = append(items,
		item(filepath.Join(oldRoms, "console", console[4].file), console[4].label, goodCore, db1), // dead
		item(filepath.Join(oldRoms, "console", console[5].file), console[5].label, goodCore, db1), // dead
		item(filepath.Join(roms, "console", console[1].file), console[1].label, goodCore, db1),    // duplicate
		item(filepath.Join(roms, "console", "bundle.zip")+"#inner_game.rom", "Inner Zip Adventure", goodCore, db1),
		item(filepath.Join(oldRoms, "console", "missing_bundle.zip")+"#gone.rom", "Vanished Zip Adventure", goodCore, db1),
		item(filepath.Join(roms, "console", console[3].file), "Mossy Dungeon Tales (Alt Core)", badCore, db1),
	)
	items[len(items)-1].SetString("custom_field", "kept by the doctor") // unknown fields survive
	if err := mk(db1, items...); err != nil {
		return "", err
	}
	db2 := "Demo Handheld.lpl"
	if err := mk(db2,
		item(filepath.Join(roms, "handheld", "tiny_tractor_rally.rom"), "Tiny Tractor Rally", goodCore, db2),
		item(filepath.Join(roms, "handheld", "glitch_garden.rom"), "Glitch Garden", "DETECT", db2),
	); err != nil {
		return "", err
	}
	db3 := "Demo Arcade.lpl"
	if err := mk(db3,
		item(filepath.Join(oldRoms, "arcade", "neon_alley_brawl.rom"), "Neon Alley Brawl", goodCore, db3),
		item(filepath.Join(oldRoms, "arcade", "cosmic_pancake_panic.rom"), "Cosmic Pancake Panic", goodCore, db3),
	); err != nil {
		return "", err
	}
	if err := writeFile(filepath.Join(pl, "Legacy Old.lpl"), []byte("/old/path/game.rom\nSome Game\nDETECT\nDETECT\n00000000|crc\nLegacy.lpl\n")); err != nil {
		return "", err
	}
	if err := writeFile(filepath.Join(pl, "Broken.lpl"), []byte("{\n  \"version\": \"1.5\",\n  \"items\": [\n    {\"path\": \"x")); err != nil {
		return "", err
	}
	cfg := fmt.Sprintf("playlist_directory = \"%s\"\nthumbnails_directory = \"%s\"\nlibretro_directory = \"%s\"\n", pl, thumbs, cores)
	if err := writeFile(filepath.Join(root, "retroarch.cfg"), []byte(cfg)); err != nil {
		return "", err
	}
	return root, nil
}

func writeFile(p string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	return os.WriteFile(p, data, 0o644)
}
