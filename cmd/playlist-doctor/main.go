// Command playlist-doctor finds and fixes broken RetroArch playlists.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/lordciber12/retroarch-playlist-doctor/internal/demo"
	"github.com/lordciber12/retroarch-playlist-doctor/internal/detect"
	"github.com/lordciber12/retroarch-playlist-doctor/internal/fix"
	"github.com/lordciber12/retroarch-playlist-doctor/internal/scan"
)

// Version is overridden at build time with -ldflags "-X main.Version=...".
var Version = "0.1.0-dev"

// isRunning is replaced in tests.
var isRunning = detect.RetroArchRunning

const usage = `RetroArch Playlist Doctor ` + "%s" + ` - find and fix broken RetroArch playlists

Usage:
  playlist-doctor scan    [--dir DIR] [--json] [playlist.lpl ...]
  playlist-doctor fix     [--dir DIR] [options] [--apply] [playlist.lpl ...]
  playlist-doctor restore [--dir DIR] [--list] [--backup NAME|PATH] [--apply]
  playlist-doctor demo    --out DIR
  playlist-doctor gui     [--dir DIR] [--port N] [--no-open]
  playlist-doctor version

Common flags: --dir (RetroArch config folder), --playlists, --thumbnails, --cores, --json
Fix options:  --remove-dead  --dedupe  --remap OLD=NEW (repeatable)
              --reset-missing-cores  --rename-thumbs
Fix and restore only change files when --apply is given (otherwise: dry run).
Backups go to <playlists>/playlist-doctor-backups/<timestamp>/.
`

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

type common struct {
	dir, playlists, thumbs, cores string
	json                          bool
}

func (c *common) register(fs *flag.FlagSet) {
	fs.StringVar(&c.dir, "dir", "", "RetroArch config directory (default: auto-detect)")
	fs.StringVar(&c.playlists, "playlists", "", "playlist directory override")
	fs.StringVar(&c.thumbs, "thumbnails", "", "thumbnails directory override")
	fs.StringVar(&c.cores, "cores", "", "cores directory override")
	fs.BoolVar(&c.json, "json", false, "machine-readable JSON output")
}

func (c *common) resolve() (*detect.Dirs, error) {
	d, err := detect.Find(c.dir, detect.CurrentEnv())
	if err != nil {
		if c.playlists == "" {
			return nil, err
		}
		d = &detect.Dirs{Source: "flags"}
	}
	if c.playlists != "" {
		d.Playlists = c.playlists
	}
	if c.thumbs != "" {
		d.Thumbnails = c.thumbs
	}
	if c.cores != "" {
		d.Cores = c.cores
	}
	return d, nil
}

func (c *common) files(d *detect.Dirs, args []string) ([]string, error) {
	if len(args) > 0 {
		return args, nil
	}
	files, err := scan.ListPlaylists(d.Playlists)
	if err != nil {
		return nil, fmt.Errorf("cannot read playlist folder: %w", err)
	}
	return files, nil
}

type multi []string

func (m *multi) String() string     { return strings.Join(*m, ",") }
func (m *multi) Set(v string) error { *m = append(*m, v); return nil }

func run(args []string, out, errw io.Writer) int {
	globalJSON := false
	for len(args) > 0 && args[0] == "--json" {
		globalJSON = true
		args = args[1:]
	}
	if len(args) == 0 {
		fmt.Fprintf(errw, usage, Version)
		return 2
	}
	cmd, rest := args[0], args[1:]
	if globalJSON {
		rest = append([]string{"--json"}, rest...)
	}
	var err error
	switch cmd {
	case "scan":
		err = cmdScan(rest, out, errw)
	case "fix":
		err = cmdFix(rest, out, errw)
	case "restore":
		err = cmdRestore(rest, out, errw)
	case "demo":
		err = cmdDemo(rest, out, errw)
	case "gui":
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		err = cmdGUI(ctx, rest, out, errw, nil)
		stop()
	case "version", "--version", "-v":
		fmt.Fprintln(out, "playlist-doctor", Version)
		return 0
	case "help", "--help", "-h":
		fmt.Fprintf(out, usage, Version)
		return 0
	default:
		fmt.Fprintf(errw, "unknown command %q\n\n", cmd)
		fmt.Fprintf(errw, usage, Version)
		return 2
	}
	if errors.Is(err, flag.ErrHelp) {
		return 0
	}
	if err != nil {
		var ue usageError
		fmt.Fprintln(errw, "error:", err)
		if errors.As(err, &ue) {
			return 2
		}
		return 1
	}
	return 0
}

type usageError struct{ error }

func newFlags(name string, errw io.Writer) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(errw)
	return fs
}

func parse(fs *flag.FlagSet, args []string) error {
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return err
		}
		return usageError{err}
	}
	return nil
}

func printJSON(out io.Writer, v any) error {
	enc := json.NewEncoder(out)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	return enc.Encode(v)
}

func newContext(d *detect.Dirs) *scan.Context {
	return scan.NewContext(d.Root, d.Thumbnails, d.Cores)
}

func cmdScan(args []string, out, errw io.Writer) error {
	var c common
	fs := newFlags("scan", errw)
	c.register(fs)
	if err := parse(fs, args); err != nil {
		return err
	}
	d, err := c.resolve()
	if err != nil {
		return err
	}
	files, err := c.files(d, fs.Args())
	if err != nil {
		return err
	}
	ctx := newContext(d)
	reports := []*scan.Report{}
	for _, f := range files {
		reports = append(reports, scan.File(f, ctx))
	}
	if c.json {
		return printJSON(out, map[string]any{
			"tool": "playlist-doctor", "version": Version, "dirs": d, "playlists": reports, "summary": summarize(reports),
		})
	}
	fmt.Fprintf(out, "RetroArch folder: %s (%s)\nPlaylists: %s\n\n", d.Root, d.Source, d.Playlists)
	for _, r := range reports {
		printReport(out, r)
	}
	s := summarize(reports)
	fmt.Fprintf(out, "Summary: %d playlists, %d entries, %d dead paths, %d duplicates, %d missing cores, %d thumbnail mismatches\n",
		s["playlists"], s["entries"], s["dead_paths"], s["duplicate_entries"], s["missing_cores"], s["thumbnail_mismatches"])
	return nil
}

func summarize(rs []*scan.Report) map[string]int {
	s := map[string]int{"playlists": len(rs), "entries": 0, "dead_paths": 0, "duplicate_entries": 0, "missing_cores": 0,
		"thumbnail_mismatches": 0, "thumbnails_missing": 0, "unreadable": 0, "legacy": 0}
	for _, r := range rs {
		s["entries"] += r.Entries
		s["dead_paths"] += len(r.Dead)
		s["missing_cores"] += len(r.MissingCores)
		for _, g := range r.Duplicates {
			s["duplicate_entries"] += len(g.Indexes) - 1
		}
		for _, t := range r.Thumbs {
			if t.Status == "mismatch" {
				s["thumbnail_mismatches"]++
			} else {
				s["thumbnails_missing"]++
			}
		}
		switch r.Format {
		case "unreadable":
			s["unreadable"]++
		case "legacy":
			s["legacy"]++
		}
	}
	return s
}

func printReport(out io.Writer, r *scan.Report) {
	if r.Format != "json" {
		fmt.Fprintf(out, "%s  [%s] score 0/100\n  %s\n\n", r.File, r.Format, r.Error)
		return
	}
	fmt.Fprintf(out, "%s  score %d/100  (%d entries)\n", r.File, r.Score, r.Entries)
	for _, d := range r.Dead {
		fmt.Fprintf(out, "  dead path:     #%d %s -> %s (%s)\n", d.Index+1, d.Label, d.Path, d.Reason)
	}
	for _, g := range r.Duplicates {
		nums := make([]string, len(g.Indexes))
		for i, ix := range g.Indexes {
			nums[i] = fmt.Sprintf("#%d", ix+1)
		}
		fmt.Fprintf(out, "  duplicate:     %s -> %s\n", strings.Join(nums, ", "), g.Path)
	}
	for _, m := range r.MissingCores {
		fmt.Fprintf(out, "  missing core:  #%d %s -> %s\n", m.Index+1, m.Label, m.CorePath)
	}
	for _, t := range r.Thumbs {
		if t.Status == "mismatch" {
			fmt.Fprintf(out, "  thumb mismatch: #%d %s: %s has %q, RetroArch looks for %q\n", t.Index+1, t.Label, t.Kind, t.Found, t.Expected)
		}
	}
	missing := 0
	for _, t := range r.Thumbs {
		if t.Status == "missing" {
			missing++
		}
	}
	if missing > 0 {
		fmt.Fprintf(out, "  thumbnails missing (info only): %d\n", missing)
	}
	for _, n := range r.Notes {
		fmt.Fprintf(out, "  note: %s\n", n)
	}
	fmt.Fprintln(out)
}

func cmdFix(args []string, out, errw io.Writer) error {
	var c common
	var remaps multi
	var o fix.Options
	var backupDir string
	fs := newFlags("fix", errw)
	c.register(fs)
	fs.BoolVar(&o.RemoveDead, "remove-dead", false, "remove entries whose content file is missing")
	fs.BoolVar(&o.Dedupe, "dedupe", false, "remove duplicate entries (same path and core)")
	fs.Var(&remaps, "remap", "rewrite a path prefix: OLD=NEW (repeatable)")
	fs.BoolVar(&o.ResetMissingCores, "reset-missing-cores", false, "set missing cores to DETECT")
	fs.BoolVar(&o.RenameThumbs, "rename-thumbs", false, "rename thumbnail files so RetroArch finds them")
	fs.BoolVar(&o.Apply, "apply", false, "write changes (default is a dry run)")
	fs.BoolVar(&o.Force, "force", false, "do not refuse when RetroArch seems to be running")
	fs.StringVar(&backupDir, "backup-dir", "", "backup root (default: <playlists>/playlist-doctor-backups)")
	verbose := fs.Bool("verbose", false, "list every change in text output")
	if err := parse(fs, args); err != nil {
		return err
	}
	for _, r := range remaps {
		old, nw, ok := strings.Cut(r, "=")
		if !ok || old == "" {
			return usageError{fmt.Errorf("--remap needs OLD=NEW, got %q", r)}
		}
		o.Remaps = append(o.Remaps, fix.Remap{Old: old, New: nw})
	}
	if !o.RemoveDead && !o.Dedupe && !o.ResetMissingCores && !o.RenameThumbs && len(o.Remaps) == 0 {
		return usageError{errors.New("nothing to do: choose at least one of --remove-dead --dedupe --remap --reset-missing-cores --rename-thumbs")}
	}
	d, err := c.resolve()
	if err != nil {
		return err
	}
	files, err := c.files(d, fs.Args())
	if err != nil {
		return err
	}
	o.BackupRoot, o.Version, o.Running = backupDir, Version, isRunning
	res, ferr := fix.Run(files, newContext(d), o)
	if c.json {
		if err := printJSON(out, map[string]any{"tool": "playlist-doctor", "version": Version, "dry_run": !o.Apply,
			"applied": res.Applied, "backup_dir": res.BackupDir, "playlists": res.Playlists, "error": errString(ferr)}); err != nil {
			return err
		}
		return ferr
	}
	if !o.Apply {
		fmt.Fprintln(out, "DRY RUN - no files were changed. Add --apply to write the changes.")
	}
	for _, p := range res.Playlists {
		if p.Error != "" {
			fmt.Fprintf(out, "%s: skipped (%s)\n", p.File, p.Error)
			continue
		}
		fmt.Fprintf(out, "%s: %d -> %d entries; %d remapped, %d dead removed, %d duplicates removed, %d cores reset, %d thumbnails renamed\n",
			p.File, p.EntriesBefore, p.EntriesAfter, p.Remapped, p.Removed, p.Deduped, p.CoresReset, p.ThumbsRenamed)
		if *verbose || !o.Apply {
			for _, line := range p.Details {
				fmt.Fprintln(out, "    "+line)
			}
		}
	}
	if ferr != nil {
		return ferr
	}
	if res.BackupDir != "" {
		fmt.Fprintln(out, "Backup of the originals:", res.BackupDir)
		fmt.Fprintln(out, "Undo with: playlist-doctor restore --apply")
	}
	return nil
}

func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func cmdRestore(args []string, out, errw io.Writer) error {
	var c common
	var list, apply, force bool
	var backup, backupRoot string
	fs := newFlags("restore", errw)
	c.register(fs)
	fs.BoolVar(&list, "list", false, "list available backups")
	fs.StringVar(&backup, "backup", "", "backup name or path (default: the newest)")
	fs.StringVar(&backupRoot, "backup-dir", "", "backup root (default: <playlists>/playlist-doctor-backups)")
	fs.BoolVar(&apply, "apply", false, "restore the files (default is a dry run)")
	fs.BoolVar(&force, "force", false, "do not refuse when RetroArch seems to be running")
	if err := parse(fs, args); err != nil {
		return err
	}
	root := backupRoot
	if root == "" {
		d, err := c.resolve()
		if err != nil {
			return err
		}
		root = filepath.Join(d.Playlists, fix.BackupDirName)
	}
	infos, err := fix.ListBackups(root)
	if err != nil {
		return err
	}
	if list {
		if c.json {
			return printJSON(out, map[string]any{"backup_root": root, "backups": infos})
		}
		for _, b := range infos {
			fmt.Fprintf(out, "%s  %s  %d file(s)\n", b.Name, b.Created, b.Files)
		}
		if len(infos) == 0 {
			fmt.Fprintln(out, "no backups in", root)
		}
		return nil
	}
	var dir string
	switch {
	case backup == "" && len(infos) > 0:
		dir = infos[len(infos)-1].Path
	case backup == "":
		return fmt.Errorf("no backups found in %s", root)
	case filepath.IsAbs(backup) || strings.ContainsAny(backup, `/\`):
		dir = backup
	default:
		dir = filepath.Join(root, backup)
	}
	res, rerr := fix.Restore(dir, fix.RestoreOptions{Apply: apply, Force: force, BackupRoot: root, Running: isRunning, Version: Version})
	if res == nil {
		return rerr
	}
	if c.json {
		if err := printJSON(out, map[string]any{"dry_run": !apply, "result": res, "error": errString(rerr)}); err != nil {
			return err
		}
		return rerr
	}
	if !apply {
		fmt.Fprintln(out, "DRY RUN - no files were changed. Add --apply to restore.")
	}
	fmt.Fprintln(out, "Backup:", res.Backup)
	for _, f := range res.Restored {
		fmt.Fprintln(out, "  restore", f)
	}
	for _, f := range res.Unrenamed {
		fmt.Fprintln(out, "  rename back", f)
	}
	if rerr != nil {
		return rerr
	}
	if res.SafetyDir != "" {
		fmt.Fprintln(out, "The files that were replaced are saved in", res.SafetyDir)
	}
	return nil
}

func cmdDemo(args []string, out, errw io.Writer) error {
	fs := newFlags("demo", errw)
	dir := fs.String("out", "", "folder to create the demo RetroArch directory in")
	if err := parse(fs, args); err != nil {
		return err
	}
	if *dir == "" {
		return usageError{errors.New("demo needs --out DIR")}
	}
	root, err := demo.Generate(*dir)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "Demo RetroArch folder created: %s\nTry:\n  playlist-doctor scan --dir %q\n  playlist-doctor fix --dir %q --remap %q --remove-dead --dedupe\n",
		root, root, root, filepath.Join(root, "old_roms")+"="+filepath.Join(root, "roms"))
	return nil
}
