package gui

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/lordciber12/retroarch-playlist-doctor/internal/demo"
)

const tok = "secret-token"

func setup(t *testing.T) (string, *httptest.Server) {
	t.Helper()
	dir, err := demo.Generate(filepath.Join(t.TempDir(), "demo"))
	if err != nil {
		t.Fatal(err)
	}
	h := NewWithConfig(Config{Dir: dir, Token: tok, Version: "test",
		Running: func() (bool, string) { return false, "" }})
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return dir, srv
}

func do(t *testing.T, method, url, body string, hdr map[string]string) (int, []byte) {
	t.Helper()
	req, err := http.NewRequest(method, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range hdr {
		if k == "Host" {
			req.Host = v
			continue
		}
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, b
}

func authed(t *testing.T, method, url, body string) (int, []byte) {
	return do(t, method, url, body, map[string]string{"X-Token": tok})
}

func hashDir(t *testing.T, dir string) string {
	t.Helper()
	var lines []string
	err := filepath.Walk(dir, func(p string, fi os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		if fi.IsDir() {
			lines = append(lines, "d "+rel)
			return nil
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(data)
		lines = append(lines, "f "+rel+" "+hex.EncodeToString(sum[:]))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(lines)
	h := sha256.Sum256([]byte(strings.Join(lines, "\n")))
	return hex.EncodeToString(h[:])
}

func TestInfoAndScan(t *testing.T) {
	_, srv := setup(t)
	code, b := authed(t, "GET", srv.URL+"/api/info", "")
	if code != 200 || !strings.Contains(string(b), "playlist-doctor") {
		t.Fatalf("info: %d %s", code, b)
	}
	code, b = authed(t, "GET", srv.URL+"/api/scan", "")
	if code != 200 {
		t.Fatalf("scan: %d %s", code, b)
	}
	var out struct {
		Playlists []struct {
			Name string `json:"name"`
			Dead []any  `json:"dead_paths"`
		} `json:"playlists"`
	}
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	if len(out.Playlists) < 3 {
		t.Fatalf("expected demo playlists, got %s", b)
	}
	found := false
	for _, p := range out.Playlists {
		if p.Name == "Demo Console One" && len(p.Dead) > 0 {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected dead paths in Demo Console One: %s", b)
	}
	if code, _ := do(t, "GET", srv.URL+"/", "", nil); code != 200 {
		t.Fatalf("index: %d", code)
	}
}

func TestNoTokenOrWrongToken(t *testing.T) {
	_, srv := setup(t)
	if code, _ := do(t, "GET", srv.URL+"/api/info", "", nil); code != 401 {
		t.Fatalf("no token: %d", code)
	}
	if code, _ := do(t, "GET", srv.URL+"/api/scan", "", map[string]string{"X-Token": "nope"}); code != 401 {
		t.Fatalf("wrong token: %d", code)
	}
	if code, _ := do(t, "POST", srv.URL+"/api/apply", `{"confirm":true,"remove_dead":true}`, nil); code != 401 {
		t.Fatalf("apply no token: %d", code)
	}
}

func TestBadHost(t *testing.T) {
	_, srv := setup(t)
	for _, h := range []string{"evil.example.com", "evil.example.com:80", "127.0.0.1.evil.com:80", "127.0.0.1"} {
		if code, _ := do(t, "GET", srv.URL+"/api/info", "", map[string]string{"X-Token": tok, "Host": h}); code != 403 {
			t.Errorf("host %q: %d", h, code)
		}
	}
	// localhost with the listener's own port is accepted.
	port := srv.URL[strings.LastIndex(srv.URL, ":")+1:]
	if code, _ := do(t, "GET", srv.URL+"/api/info", "", map[string]string{"X-Token": tok, "Host": "localhost:" + port}); code != 200 {
		t.Errorf("localhost: %d", code)
	}
	// a loopback name with another port is rejected.
	if code, _ := do(t, "GET", srv.URL+"/api/info", "", map[string]string{"X-Token": tok, "Host": "localhost:1"}); code != 403 {
		t.Errorf("wrong port: %d", code)
	}
}

func TestAllowedHostsConfig(t *testing.T) {
	dir, _ := setup(t)
	h := NewWithConfig(Config{Dir: dir, Token: tok, AllowedHosts: []string{"127.0.0.1:9999"}})
	for host, want := range map[string]int{"127.0.0.1:9999": 200, "localhost:9999": 403} {
		req := httptest.NewRequest("GET", "/api/info", nil)
		req.Host = host
		req.Header.Set("X-Token", tok)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Errorf("%s: %d want %d", host, rec.Code, want)
		}
	}
}

func TestMethodsAndLimits(t *testing.T) {
	_, srv := setup(t)
	if code, _ := authed(t, "GET", srv.URL+"/api/apply", ""); code != 405 {
		t.Errorf("GET apply: %d", code)
	}
	if code, _ := authed(t, "POST", srv.URL+"/api/info", `{}`); code != 405 {
		t.Errorf("POST info: %d", code)
	}
	big := `{"files":["` + strings.Repeat("a", MaxBody+10) + `"]}`
	if code, _ := authed(t, "POST", srv.URL+"/api/preview", big); code != 413 {
		t.Errorf("big body: %d", code)
	}
	if code, _ := authed(t, "POST", srv.URL+"/api/preview", `{"remove_dead":true,"bogus":1}`); code != 400 {
		t.Errorf("unknown field: %d", code)
	}
	if code, _ := do(t, "POST", srv.URL+"/api/preview", `{"remove_dead":true}`, map[string]string{"X-Token": tok, "Content-Type": "text/plain"}); code != 415 {
		t.Errorf("content type: %d", code)
	}
	req, _ := http.NewRequest("GET", srv.URL+"/api/info", nil)
	req.Header.Set("X-Token", tok)
	req.Header.Set("Origin", "http://evil.example")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.Header.Get("Access-Control-Allow-Origin") != "" {
		t.Error("CORS header must not be set")
	}
}

func TestApplyWithoutConfirm(t *testing.T) {
	dir, srv := setup(t)
	before := hashDir(t, dir)
	for _, body := range []string{`{"remove_dead":true}`, `{"remove_dead":true,"confirm":false}`} {
		if code, _ := authed(t, "POST", srv.URL+"/api/apply", body); code != 400 {
			t.Errorf("apply %s: %d", body, code)
		}
	}
	if code, _ := authed(t, "POST", srv.URL+"/api/restore", `{}`); code != 400 {
		t.Errorf("restore without confirm: %d", code)
	}
	if hashDir(t, dir) != before {
		t.Error("directory changed")
	}
}

const allFixes = `"remove_dead":true,"dedupe":true,"reset_missing_cores":true,"rename_thumbs":true`

func TestPreviewWritesNothing(t *testing.T) {
	dir, srv := setup(t)
	before := hashDir(t, dir)
	code, b := authed(t, "POST", srv.URL+"/api/preview", `{`+allFixes+`}`)
	if code != 200 {
		t.Fatalf("preview: %d %s", code, b)
	}
	if !strings.Contains(string(b), `"changed":true`) {
		t.Fatalf("preview should report changes: %s", b)
	}
	if hashDir(t, dir) != before {
		t.Fatal("preview modified the directory")
	}
	if _, err := os.Stat(filepath.Join(dir, "playlists", "playlist-doctor-backups")); err == nil {
		t.Fatal("preview created a backup folder")
	}
}

func TestApplyAndRestore(t *testing.T) {
	dir, srv := setup(t)
	pl := filepath.Join(dir, "playlists", "Demo Console One.lpl")
	orig, err := os.ReadFile(pl)
	if err != nil {
		t.Fatal(err)
	}
	code, b := authed(t, "POST", srv.URL+"/api/apply", `{`+allFixes+`,"confirm":true}`)
	if code != 200 {
		t.Fatalf("apply: %d %s", code, b)
	}
	var res struct {
		Applied   bool   `json:"applied"`
		BackupDir string `json:"backup_dir"`
	}
	if err := json.Unmarshal(b, &res); err != nil {
		t.Fatal(err)
	}
	if !res.Applied || res.BackupDir == "" {
		t.Fatalf("unexpected result: %s", b)
	}
	if st, err := os.Stat(res.BackupDir); err != nil || !st.IsDir() {
		t.Fatalf("backup dir missing: %v", err)
	}
	fixed, _ := os.ReadFile(pl)
	if string(fixed) == string(orig) {
		t.Fatal("playlist was not changed")
	}
	// the dead entries are gone
	code, b = authed(t, "GET", srv.URL+"/api/scan", "")
	if code != 200 || strings.Contains(string(b), "old_roms") {
		t.Fatalf("dead paths remain after apply: %d %s", code, b)
	}

	code, b = authed(t, "GET", srv.URL+"/api/backups", "")
	if code != 200 {
		t.Fatalf("backups: %d %s", code, b)
	}
	var bl struct {
		Backups []struct{ Name string } `json:"backups"`
	}
	if err := json.Unmarshal(b, &bl); err != nil || len(bl.Backups) != 1 {
		t.Fatalf("backups: %v %s", err, b)
	}

	if code, _ := authed(t, "POST", srv.URL+"/api/restore", `{"confirm":true,"backup":"../x"}`); code != 404 {
		t.Errorf("traversal name: %d", code)
	}
	code, b = authed(t, "POST", srv.URL+"/api/restore", `{"confirm":true,"backup":"`+bl.Backups[0].Name+`"}`)
	if code != 200 {
		t.Fatalf("restore: %d %s", code, b)
	}
	back, _ := os.ReadFile(pl)
	if string(back) != string(orig) {
		t.Fatal("restore did not bring back the original playlist")
	}
}

func TestBrokenDir(t *testing.T) {
	h := New(filepath.Join(t.TempDir(), "missing"), tok)
	req := httptest.NewRequest("GET", "/api/info", nil)
	req.Host = "127.0.0.1:1"
	req.Header.Set("X-Token", tok)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 500 {
		t.Fatalf("got %d", rec.Code)
	}
}

func TestDemoEndpoint(t *testing.T) {
	realDir := t.TempDir() // a RetroArch dir with no playlists
	tmp := t.TempDir()
	app := NewApp(Config{Dir: realDir, Token: tok, Version: "test", TempDir: tmp,
		Running: func() (bool, string) { return false, "" }})
	srv := httptest.NewServer(app)
	defer srv.Close()

	if code, _ := do(t, "POST", srv.URL+"/api/demo", `{}`, nil); code != 401 {
		t.Fatalf("demo without token: %d", code)
	}
	if code, _ := authed(t, "GET", srv.URL+"/api/demo", ""); code != 405 {
		t.Fatalf("demo GET: %d", code)
	}
	if code, _ := authed(t, "POST", srv.URL+"/api/demo", `{"x":1}`); code != 400 {
		t.Fatalf("demo unknown field: %d", code)
	}
	_, b := authed(t, "GET", srv.URL+"/api/scan", "")
	if strings.Contains(string(b), "Demo Console") {
		t.Fatalf("real dir should not contain demo playlists: %s", b)
	}
	code, b := authed(t, "POST", srv.URL+"/api/demo", `{}`)
	if code != 200 {
		t.Fatalf("demo: %d %s", code, b)
	}
	var info struct {
		Dirs struct{ Root string } `json:"dirs"`
	}
	if err := json.Unmarshal(b, &info); err != nil || !strings.HasPrefix(info.Dirs.Root, tmp) {
		t.Fatalf("demo dir not under temp dir: %v %s", err, b)
	}
	code, b = authed(t, "GET", srv.URL+"/api/scan", "")
	if code != 200 || !strings.Contains(string(b), "Demo Console One") {
		t.Fatalf("scan after demo: %d %s", code, b)
	}
	if _, b = authed(t, "GET", srv.URL+"/api/info", ""); !strings.Contains(string(b), `"demo":true`) {
		t.Fatalf("info should report demo: %s", b)
	}
	// a second call replaces the first demo dir
	if code, b = authed(t, "POST", srv.URL+"/api/demo", `{}`); code != 200 {
		t.Fatalf("second demo: %d %s", code, b)
	}
	if ents, _ := os.ReadDir(tmp); len(ents) != 1 {
		t.Fatalf("expected exactly one demo dir in temp, got %d", len(ents))
	}
	// the real directory is untouched and Close removes the demo data
	if ents, _ := os.ReadDir(realDir); len(ents) != 0 {
		t.Fatalf("real dir was modified: %v", ents)
	}
	if err := app.Close(); err != nil {
		t.Fatal(err)
	}
	if ents, _ := os.ReadDir(tmp); len(ents) != 0 {
		t.Fatalf("demo data not cleaned up: %v", ents)
	}
}

func TestDemoWhenNoDirectory(t *testing.T) {
	tmp := t.TempDir()
	app := NewApp(Config{Token: tok, TempDir: tmp, DirError: os.ErrNotExist,
		Running: func() (bool, string) { return false, "" }})
	defer app.Close()
	srv := httptest.NewServer(app)
	defer srv.Close()
	if code, _ := authed(t, "GET", srv.URL+"/api/scan", ""); code != 500 {
		t.Fatalf("scan without dir: %d", code)
	}
	if code, b := authed(t, "POST", srv.URL+"/api/demo", `{}`); code != 200 {
		t.Fatalf("demo without dir: %d %s", code, b)
	}
	if code, _ := authed(t, "GET", srv.URL+"/api/scan", ""); code != 200 {
		t.Fatalf("scan after demo: %d", code)
	}
}
