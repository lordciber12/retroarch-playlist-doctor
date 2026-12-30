// Package gui is a local-only HTTP JSON API (plus a placeholder page) on top of
// the scan and fix packages. It is meant to be bound to 127.0.0.1 only.
//
// Security model: every request must carry an allowed Host header (blocks DNS
// rebinding), every /api/ request must carry the X-Token header, mutations are
// POST-only with a JSON body of at most 1 MB, and no CORS headers are sent.
package gui

import (
	"crypto/subtle"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"path/filepath"
	"strings"
	"sync"

	"github.com/lordciber12/retroarch-playlist-doctor/internal/detect"
	"github.com/lordciber12/retroarch-playlist-doctor/internal/fix"
	"github.com/lordciber12/retroarch-playlist-doctor/internal/scan"
)

//go:embed web/index.html
var webFS embed.FS

// MaxBody is the largest accepted request body in bytes.
const MaxBody = 1 << 20

// Config configures the handler.
type Config struct {
	Dir   string // RetroArch directory
	Token string // required in the X-Token header of /api/ requests
	// AllowedHosts, if non-empty, is the exact list of accepted Host header
	// values (e.g. "127.0.0.1:8080"). If empty, the host name must be
	// 127.0.0.1 or localhost, and the port must match the port of the
	// listener that accepted the connection (when known).
	AllowedHosts []string
	Version      string
	// Running reports whether RetroArch seems to be running; defaults to
	// detect.RetroArchRunning. Writes are refused while it returns true.
	Running func() (bool, string)
}

// New returns the handler for the RetroArch directory dir.
func New(dir string, token string) http.Handler {
	return NewWithConfig(Config{Dir: dir, Token: token})
}

type server struct {
	cfg  Config
	dirs *detect.Dirs
	err  error
	mu   sync.Mutex // serialises mutations
}

// NewWithConfig returns the handler for cfg.
func NewWithConfig(cfg Config) http.Handler {
	if cfg.Running == nil {
		cfg.Running = detect.RetroArchRunning
	}
	if cfg.Version == "" {
		cfg.Version = "gui"
	}
	s := &server{cfg: cfg}
	s.dirs, s.err = detect.Load(cfg.Dir, "--dir")
	mux := http.NewServeMux()
	mux.HandleFunc("/api/info", s.api(http.MethodGet, s.info))
	mux.HandleFunc("/api/scan", s.api(http.MethodGet, s.scan))
	mux.HandleFunc("/api/preview", s.api(http.MethodPost, s.preview))
	mux.HandleFunc("/api/apply", s.api(http.MethodPost, s.apply))
	mux.HandleFunc("/api/backups", s.api(http.MethodGet, s.backups))
	mux.HandleFunc("/api/restore", s.api(http.MethodPost, s.restore))
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		if !s.authed(r) {
			writeErr(w, http.StatusUnauthorized, "missing or wrong X-Token")
			return
		}
		writeErr(w, http.StatusNotFound, "unknown endpoint")
	})
	mux.HandleFunc("/", s.index)
	return s.hostGuard(mux)
}

func (s *server) hostGuard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.hostAllowed(r) {
			writeErr(w, http.StatusForbidden, "host not allowed")
			return
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

func (s *server) hostAllowed(r *http.Request) bool {
	if len(s.cfg.AllowedHosts) > 0 {
		for _, h := range s.cfg.AllowedHosts {
			if strings.EqualFold(h, r.Host) {
				return true
			}
		}
		return false
	}
	host, port, err := net.SplitHostPort(r.Host)
	if err != nil || port == "" {
		return false
	}
	if host != "127.0.0.1" && !strings.EqualFold(host, "localhost") {
		return false
	}
	if la, ok := r.Context().Value(http.LocalAddrContextKey).(net.Addr); ok {
		if _, lport, err := net.SplitHostPort(la.String()); err == nil && lport != port {
			return false
		}
	}
	return true
}

func (s *server) authed(r *http.Request) bool {
	if s.cfg.Token == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Token")), []byte(s.cfg.Token)) == 1
}

// api wraps an /api/ handler with token, method and body-size checks.
func (s *server) api(method string, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.authed(r) {
			writeErr(w, http.StatusUnauthorized, "missing or wrong X-Token")
			return
		}
		if r.Method != method {
			w.Header().Set("Allow", method)
			writeErr(w, http.StatusMethodNotAllowed, "use "+method)
			return
		}
		if s.err != nil {
			writeErr(w, http.StatusInternalServerError, s.err.Error())
			return
		}
		if method == http.MethodPost {
			if ct := strings.ToLower(r.Header.Get("Content-Type")); !strings.HasPrefix(ct, "application/json") {
				writeErr(w, http.StatusUnsupportedMediaType, "Content-Type must be application/json")
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, MaxBody)
		}
		h(w, r)
	}
}

func (s *server) index(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		writeErr(w, http.StatusMethodNotAllowed, "use GET")
		return
	}
	sub, _ := fs.Sub(webFS, "web")
	data, err := fs.ReadFile(sub, "index.html")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(data)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

// decode reads a JSON body strictly; it reports the problem to the client on failure.
func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	err := dec.Decode(v)
	if err == nil {
		if _, e2 := dec.Token(); e2 != io.EOF {
			err = errors.New("unexpected data after JSON body")
		}
	}
	if err != nil {
		var mbe *http.MaxBytesError
		if errors.As(err, &mbe) {
			writeErr(w, http.StatusRequestEntityTooLarge, "request body too large (limit 1 MB)")
		} else {
			writeErr(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		}
		return false
	}
	return true
}

func (s *server) backupRoot() string { return filepath.Join(s.dirs.Playlists, fix.BackupDirName) }

func (s *server) context() *scan.Context {
	return scan.NewContext(s.dirs.Root, s.dirs.Thumbnails, s.dirs.Cores)
}

func (s *server) info(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"tool": "playlist-doctor", "version": s.cfg.Version,
		"dirs": s.dirs, "backup_root": s.backupRoot(),
	})
}

func (s *server) scan(w http.ResponseWriter, r *http.Request) {
	files, err := scan.ListPlaylists(s.dirs.Playlists)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	c := s.context()
	reports := []*scan.Report{}
	for _, f := range files {
		reports = append(reports, scan.File(f, c))
	}
	writeJSON(w, http.StatusOK, map[string]any{"playlists": reports})
}

type remapReq struct {
	Old string `json:"old"`
	New string `json:"new"`
}

type fixReq struct {
	RemoveDead        bool       `json:"remove_dead"`
	Dedupe            bool       `json:"dedupe"`
	ResetMissingCores bool       `json:"reset_missing_cores"`
	RenameThumbs      bool       `json:"rename_thumbs"`
	Remaps            []remapReq `json:"remaps"`
	Files             []string   `json:"files"` // playlist file names; empty means all
	Confirm           bool       `json:"confirm"`
}

// options validates the request and converts it to fix options and files.
func (s *server) options(q *fixReq) (fix.Options, []string, error) {
	var o fix.Options
	o.RemoveDead, o.Dedupe, o.ResetMissingCores, o.RenameThumbs = q.RemoveDead, q.Dedupe, q.ResetMissingCores, q.RenameThumbs
	for _, m := range q.Remaps {
		if m.Old == "" {
			return o, nil, errors.New("remap needs a non-empty old prefix")
		}
		o.Remaps = append(o.Remaps, fix.Remap{Old: m.Old, New: m.New})
	}
	if !o.RemoveDead && !o.Dedupe && !o.ResetMissingCores && !o.RenameThumbs && len(o.Remaps) == 0 {
		return o, nil, errors.New("nothing to do: choose at least one fix option")
	}
	all, err := scan.ListPlaylists(s.dirs.Playlists)
	if err != nil {
		return o, nil, err
	}
	files := all
	if len(q.Files) > 0 {
		files = nil
		for _, n := range q.Files {
			found := ""
			for _, f := range all {
				if filepath.Base(f) == n {
					found = f
				}
			}
			if found == "" {
				return o, nil, fmt.Errorf("unknown playlist %q", n)
			}
			files = append(files, found)
		}
	}
	o.BackupRoot, o.Version, o.Running = s.backupRoot(), s.cfg.Version, s.cfg.Running
	return o, files, nil
}

func (s *server) preview(w http.ResponseWriter, r *http.Request) {
	var q fixReq
	if !decode(w, r, &q) {
		return
	}
	o, files, err := s.options(&q)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	o.Apply = false // a preview never writes
	res, err := fix.Run(files, s.context(), o)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"dry_run": true, "applied": false, "playlists": res.Playlists})
}

func (s *server) apply(w http.ResponseWriter, r *http.Request) {
	var q fixReq
	if !decode(w, r, &q) {
		return
	}
	if !q.Confirm {
		writeErr(w, http.StatusBadRequest, "confirm must be true to apply changes")
		return
	}
	o, files, err := s.options(&q)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	o.Apply = true // never Force: refuse while RetroArch is running
	s.mu.Lock()
	defer s.mu.Unlock()
	res, err := fix.Run(files, s.context(), o)
	if err != nil {
		out := map[string]any{"error": err.Error(), "applied": false}
		if res != nil {
			out["backup_dir"], out["playlists"] = res.BackupDir, res.Playlists
		}
		writeJSON(w, http.StatusInternalServerError, out)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"dry_run": false, "applied": res.Applied, "backup_dir": res.BackupDir, "playlists": res.Playlists})
}

func (s *server) backups(w http.ResponseWriter, r *http.Request) {
	infos, err := fix.ListBackups(s.backupRoot())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"backup_root": s.backupRoot(), "backups": infos})
}

type restoreReq struct {
	Backup  string `json:"backup"` // backup folder name; empty means the newest
	Confirm bool   `json:"confirm"`
}

func (s *server) restore(w http.ResponseWriter, r *http.Request) {
	var q restoreReq
	if !decode(w, r, &q) {
		return
	}
	if !q.Confirm {
		writeErr(w, http.StatusBadRequest, "confirm must be true to restore")
		return
	}
	root := s.backupRoot()
	s.mu.Lock()
	defer s.mu.Unlock()
	infos, err := fix.ListBackups(root)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	dir := ""
	if q.Backup == "" {
		if len(infos) == 0 {
			writeErr(w, http.StatusNotFound, "no backups found")
			return
		}
		dir = infos[len(infos)-1].Path
	} else {
		for _, b := range infos { // only names that ListBackups reports are accepted
			if b.Name == q.Backup {
				dir = b.Path
			}
		}
		if dir == "" {
			writeErr(w, http.StatusNotFound, "unknown backup")
			return
		}
	}
	res, err := fix.Restore(dir, fix.RestoreOptions{Apply: true, BackupRoot: root, Running: s.cfg.Running, Version: s.cfg.Version})
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error(), "result": res})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"result": res})
}
