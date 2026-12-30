// Package detect finds the RetroArch configuration directory, reads
// retroarch.cfg and does a best-effort check for a running RetroArch.
package detect

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// Dirs are the directories the tool works with.
type Dirs struct {
	Root       string `json:"root"`
	Playlists  string `json:"playlists"`
	Thumbnails string `json:"thumbnails"`
	Cores      string `json:"cores"`
	Source     string `json:"source"`
}

// Env carries the environment inputs for Candidates so it is testable.
type Env struct {
	GOOS, Home, AppData, XDGConfig string
}

// CurrentEnv reads the real environment.
func CurrentEnv() Env {
	home, _ := os.UserHomeDir()
	return Env{GOOS: runtime.GOOS, Home: home, AppData: os.Getenv("APPDATA"), XDGConfig: os.Getenv("XDG_CONFIG_HOME")}
}

// Candidate is a possible RetroArch directory.
type Candidate struct{ Kind, Path string }

// Candidates lists the usual RetroArch locations for the platform, best first.
func Candidates(e Env) []Candidate {
	var c []Candidate
	switch e.GOOS {
	case "windows":
		if e.AppData != "" {
			c = append(c, Candidate{"windows", e.AppData + `\RetroArch`})
		}
	case "darwin":
		c = append(c, Candidate{"macos", filepath.Join(e.Home, "Library", "Application Support", "RetroArch")})
	default:
		if e.XDGConfig != "" {
			c = append(c, Candidate{"linux-xdg", filepath.Join(e.XDGConfig, "retroarch")})
		}
		c = append(c,
			Candidate{"linux", filepath.Join(e.Home, ".config", "retroarch")},
			Candidate{"flatpak", filepath.Join(e.Home, ".var", "app", "org.libretro.RetroArch", "config", "retroarch")},
			Candidate{"snap", filepath.Join(e.Home, "snap", "retroarch", "current", ".config", "retroarch")},
			Candidate{"snap", filepath.Join(e.Home, "snap", "retroarch", "common", ".config", "retroarch")},
		)
	}
	return c
}

// ParseCfg parses retroarch.cfg lines of the form key = "value".
func ParseCfg(data string) map[string]string {
	m := map[string]string{}
	sc := bufio.NewScanner(strings.NewReader(data))
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || line[0] == '#' {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		v = strings.TrimSpace(v)
		if len(v) >= 2 && v[0] == '"' && v[len(v)-1] == '"' {
			v = v[1 : len(v)-1]
		}
		m[strings.TrimSpace(k)] = v
	}
	return m
}

// ResolveDir turns a retroarch.cfg directory value into a path. "default" and
// empty fall back to root/def; a leading ":" means relative to root; "~" is home.
func ResolveDir(val, root, def, home string) string {
	switch {
	case val == "" || val == "default":
		return filepath.Join(root, def)
	case strings.HasPrefix(val, ":/") || strings.HasPrefix(val, `:\`):
		return filepath.Join(root, filepath.FromSlash(strings.ReplaceAll(val[2:], `\`, "/")))
	case val == "~" || strings.HasPrefix(val, "~/") || strings.HasPrefix(val, `~\`):
		return filepath.Join(home, filepath.FromSlash(strings.ReplaceAll(val[1:], `\`, "/")))
	}
	return val
}

// Load builds Dirs for a RetroArch root, honouring retroarch.cfg if present.
func Load(root, source string) (*Dirs, error) {
	st, err := os.Stat(root)
	if err != nil || !st.IsDir() {
		return nil, fmt.Errorf("RetroArch directory %q does not exist", root)
	}
	cfg := map[string]string{}
	if data, err := os.ReadFile(filepath.Join(root, "retroarch.cfg")); err == nil {
		cfg = ParseCfg(string(data))
	}
	home, _ := os.UserHomeDir()
	return &Dirs{
		Root:       root,
		Playlists:  ResolveDir(cfg["playlist_directory"], root, "playlists", home),
		Thumbnails: ResolveDir(cfg["thumbnails_directory"], root, "thumbnails", home),
		Cores:      ResolveDir(cfg["libretro_directory"], root, "cores", home),
		Source:     source,
	}, nil
}

// Find returns Dirs for override (the --dir flag) or the first existing candidate.
func Find(override string, e Env) (*Dirs, error) {
	if override != "" {
		return Load(override, "--dir")
	}
	var tried []string
	for _, c := range Candidates(e) {
		tried = append(tried, c.Path)
		if st, err := os.Stat(c.Path); err == nil && st.IsDir() {
			return Load(c.Path, c.Kind)
		}
	}
	return nil, errors.New("no RetroArch directory found (tried: " + strings.Join(tried, ", ") + "); use --dir")
}

// RetroArchRunning is a best-effort check for a running RetroArch process.
func RetroArchRunning() (bool, string) {
	if runtime.GOOS == "windows" {
		out, err := exec.Command("tasklist", "/FI", "IMAGENAME eq retroarch.exe", "/NH").Output()
		if err == nil && strings.Contains(strings.ToLower(string(out)), "retroarch.exe") {
			return true, "retroarch.exe"
		}
		return false, ""
	}
	if ents, err := os.ReadDir("/proc"); err == nil {
		for _, e := range ents {
			if !e.IsDir() || e.Name()[0] < '0' || e.Name()[0] > '9' {
				continue
			}
			comm, err := os.ReadFile(filepath.Join("/proc", e.Name(), "comm"))
			if err == nil && strings.HasPrefix(strings.ToLower(strings.TrimSpace(string(comm))), "retroarch") {
				return true, "pid " + e.Name()
			}
		}
		return false, ""
	}
	if err := exec.Command("pgrep", "-xi", "retroarch").Run(); err == nil {
		return true, "pgrep"
	}
	return false, ""
}
