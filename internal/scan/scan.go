// Package scan analyses playlists and reports problems. It never modifies anything.
package scan

import (
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"unicode"

	"github.com/lordciber12/retroarch-playlist-doctor/internal/lpl"
	"github.com/lordciber12/retroarch-playlist-doctor/internal/pathx"
)

// Thumbnail kinds (sub directories of thumbnails/<system>/).
var ThumbKinds = []string{"Named_Boxarts", "Named_Snaps", "Named_Titles"}

// Context holds the directories and filesystem hooks used by the checks.
type Context struct {
	RetroDir, ThumbsDir, CoresDir string
	Home                          string
	Exists                        func(path string) bool
	ListDir                       func(dir string) ([]string, error)
	dirCache                      map[string][]string
}

// NewContext returns a Context using the real filesystem.
func NewContext(retroDir, thumbsDir, coresDir string) *Context {
	home, _ := os.UserHomeDir()
	return &Context{RetroDir: retroDir, ThumbsDir: thumbsDir, CoresDir: coresDir, Home: home}
}

func (c *Context) exists(p string) bool {
	if c.Exists != nil {
		return c.Exists(p)
	}
	_, err := os.Stat(p)
	return err == nil
}

func (c *Context) list(dir string) ([]string, error) {
	if c.dirCache == nil {
		c.dirCache = map[string][]string{}
	}
	if l, ok := c.dirCache[dir]; ok {
		return l, nil
	}
	var names []string
	var err error
	if c.ListDir != nil {
		names, err = c.ListDir(dir)
	} else {
		var ents []os.DirEntry
		if ents, err = os.ReadDir(dir); err == nil {
			for _, e := range ents {
				if !e.IsDir() {
					names = append(names, e.Name())
				}
			}
		}
	}
	sort.Strings(names)
	if err == nil {
		c.dirCache[dir] = names
	}
	return names, err
}

// ResetCache drops cached directory listings (after files were renamed).
func (c *Context) ResetCache() { c.dirCache = nil }

// resolve expands RetroArch's "~" and ":" (RetroArch directory) prefixes.
func (c *Context) resolve(p string) string {
	switch {
	case p == "~" || strings.HasPrefix(p, "~/") || strings.HasPrefix(p, `~\`):
		return filepath.Join(c.Home, filepath.FromSlash(strings.ReplaceAll(p[1:], `\`, "/")))
	case strings.HasPrefix(p, ":/") || strings.HasPrefix(p, `:\`):
		return filepath.Join(c.RetroDir, filepath.FromSlash(strings.ReplaceAll(p[2:], `\`, "/")))
	}
	return p
}

// Report is the result of analysing one playlist. Indexes are zero-based item positions.
type Report struct {
	File         string       `json:"file"`
	Name         string       `json:"name"`
	Format       string       `json:"format"` // json, legacy, unreadable
	Error        string       `json:"error,omitempty"`
	Entries      int          `json:"entries"`
	Dead         []Dead       `json:"dead_paths"`
	Duplicates   []DupGroup   `json:"duplicates"`
	MissingCores []CoreIssue  `json:"missing_cores"`
	Thumbs       []ThumbIssue `json:"thumbnails"`
	Notes        []string     `json:"notes"`
	Score        int          `json:"score"`
}

type Dead struct {
	Index  int    `json:"index"`
	Label  string `json:"label"`
	Path   string `json:"path"`
	Reason string `json:"reason"`
}

type DupGroup struct {
	Path    string `json:"path"`
	Indexes []int  `json:"indexes"` // first is kept by --dedupe
}

type CoreIssue struct {
	Index    int    `json:"index"`
	Label    string `json:"label"`
	CorePath string `json:"core_path"`
}

type ThumbIssue struct {
	Index    int    `json:"index"`
	Label    string `json:"label"`
	Kind     string `json:"kind"`
	Status   string `json:"status"` // mismatch (a similarly named file exists) or missing
	Expected string `json:"expected"`
	Found    string `json:"found,omitempty"`
	Dir      string `json:"dir"`
}

// SanitizeThumbName replaces the characters RetroArch replaces in thumbnail file names.
func SanitizeThumbName(label string) string {
	return strings.Map(func(r rune) rune {
		if strings.ContainsRune("&*/:`<>?\\|", r) {
			return '_'
		}
		return r
	}, label)
}

func looseKey(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// DeadReason returns why the content path is dead, or "" when it exists (or is empty).
func (c *Context) DeadReason(p string) string {
	if p == "" {
		return ""
	}
	container, _, isArc := pathx.SplitArchive(p)
	if c.exists(c.resolve(container)) {
		return ""
	}
	switch {
	case pathx.IsWindows(container) && runtime.GOOS != "windows":
		return "Windows-style path on this system (use --remap)"
	case isArc:
		return "archive not found"
	}
	return "file not found"
}

// CoreMissing reports whether core_path points to a core file that does not exist.
func (c *Context) CoreMissing(core string) bool {
	if core == "" || core == "DETECT" || core == "N/A" {
		return false
	}
	p := c.resolve(core)
	if c.exists(p) {
		return false
	}
	if !strings.ContainsAny(core, `/\`) && c.CoresDir != "" { // bare file name
		return !c.exists(filepath.Join(c.CoresDir, core))
	}
	return true
}

// DupKey identifies an entry for duplicate detection (same content with the same core).
func DupKey(it *lpl.Object) string {
	return pathx.Norm(lpl.Path(it)) + "|" + pathx.Norm(lpl.CorePath(it))
}

// ThumbStem is the thumbnail sub directory name for an item (db_name without .lpl).
func ThumbStem(it *lpl.Object, playlistName string) string {
	db := lpl.DBName(it)
	if db == "" {
		db = playlistName
	}
	return strings.TrimSuffix(db, filepath.Ext(db))
}

// Analyze checks a parsed playlist. name is the playlist file name.
func Analyze(name string, pl *lpl.Playlist, c *Context) *Report {
	r := &Report{File: name, Name: strings.TrimSuffix(name, filepath.Ext(name)), Format: "json", Entries: len(pl.Items),
		Dead: []Dead{}, Duplicates: []DupGroup{}, MissingCores: []CoreIssue{}, Thumbs: []ThumbIssue{}, Notes: []string{}}
	penalty := make([]float64, len(pl.Items))
	seen := map[string]int{}
	groups := map[int]*DupGroup{}
	var order []int
	for i, it := range pl.Items {
		label, path := lpl.Label(it), lpl.Path(it)
		if why := c.DeadReason(path); why != "" {
			r.Dead = append(r.Dead, Dead{i, label, path, why})
			penalty[i] += 1
		}
		if path != "" {
			k := DupKey(it)
			if first, ok := seen[k]; ok {
				g := groups[first]
				if g == nil {
					g = &DupGroup{Path: path, Indexes: []int{first}}
					groups[first] = g
					order = append(order, first)
				}
				g.Indexes = append(g.Indexes, i)
				penalty[i] += 0.7
			} else {
				seen[k] = i
			}
		}
		if core := lpl.CorePath(it); c.CoreMissing(core) {
			r.MissingCores = append(r.MissingCores, CoreIssue{i, label, core})
			penalty[i] += 0.5
		}
	}
	for _, f := range order {
		r.Duplicates = append(r.Duplicates, *groups[f])
	}
	c.checkThumbs(r, pl, penalty)
	if r.Entries > 0 {
		sum := 0.0
		for _, p := range penalty {
			if p > 1 {
				p = 1
			}
			sum += p
		}
		r.Score = int(100*(1-sum/float64(r.Entries)) + 0.5)
	} else {
		r.Score = 100
	}
	return r
}

func (c *Context) checkThumbs(r *Report, pl *lpl.Playlist, penalty []float64) {
	if c.ThumbsDir == "" {
		return
	}
	noDir := map[string]bool{}
	for i, it := range pl.Items {
		label := lpl.Label(it)
		if label == "" {
			continue
		}
		stem := ThumbStem(it, r.File)
		if stem == "" {
			continue
		}
		expected := SanitizeThumbName(label) + ".png"
		for _, kind := range ThumbKinds {
			dir := filepath.Join(c.ThumbsDir, stem, kind)
			names, err := c.list(dir)
			if err != nil {
				if !noDir[dir] {
					noDir[dir] = true
					if kind == ThumbKinds[0] {
						r.Notes = append(r.Notes, "no thumbnail folder: "+dir)
					}
				}
				continue
			}
			iss := ThumbIssue{Index: i, Label: label, Kind: kind, Expected: expected, Dir: dir}
			found, hit := "", false
			for _, n := range names {
				if n == expected {
					hit = true
					break
				}
			}
			if hit {
				continue
			}
			key := looseKey(label)
			for _, n := range names {
				if strings.EqualFold(filepath.Ext(n), ".png") && key != "" && looseKey(strings.TrimSuffix(n, filepath.Ext(n))) == key {
					found = n
					break
				}
			}
			if found != "" {
				iss.Status, iss.Found = "mismatch", found
				penalty[i] += 0.3
			} else {
				iss.Status = "missing"
			}
			r.Thumbs = append(r.Thumbs, iss)
		}
	}
}

// ListPlaylists returns the .lpl files of dir, sorted.
func ListPlaylists(dir string) ([]string, error) {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range ents {
		if !e.IsDir() && strings.EqualFold(filepath.Ext(e.Name()), ".lpl") {
			out = append(out, filepath.Join(dir, e.Name()))
		}
	}
	sort.Strings(out)
	return out, nil
}

// File reads and analyses one playlist file. Problems reading it become a Report
// with Format "legacy" or "unreadable" and a score of 0.
func File(path string, c *Context) *Report {
	name := filepath.Base(path)
	data, err := os.ReadFile(path)
	if err != nil {
		return failed(name, "unreadable", err.Error())
	}
	pl, err := lpl.Parse(data)
	if err != nil {
		if err == lpl.ErrLegacy {
			return failed(name, "legacy", err.Error())
		}
		return failed(name, "unreadable", err.Error())
	}
	return Analyze(name, pl, c)
}

func failed(name, format, msg string) *Report {
	return &Report{File: name, Name: strings.TrimSuffix(name, filepath.Ext(name)), Format: format, Error: msg,
		Dead: []Dead{}, Duplicates: []DupGroup{}, MissingCores: []CoreIssue{}, Thumbs: []ThumbIssue{}, Notes: []string{}}
}
