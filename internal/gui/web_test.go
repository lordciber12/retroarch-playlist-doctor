package gui

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"
)

// xmlns attributes (including the one inside the inline favicon data URI) are
// namespace identifiers, not network requests.
var xmlnsRe = regexp.MustCompile(`xmlns=(?:"[^"]*"|'[^']*')`)

func TestEmbeddedWebFiles(t *testing.T) {
	for _, name := range []string{"index.html", "app.css", "app.js"} {
		data, err := fs.ReadFile(webFS, "web/"+name)
		if err != nil {
			t.Fatalf("%s is not embedded: %v", name, err)
		}
		if len(data) < 200 {
			t.Errorf("%s looks empty (%d bytes)", name, len(data))
		}
		s := xmlnsRe.ReplaceAllString(string(data), "")
		for _, bad := range []string{"http://", "https://", "//cdn", "@import"} {
			if strings.Contains(s, bad) {
				t.Errorf("%s contains external reference %q", name, bad)
			}
		}
		if name == "app.js" && (strings.Contains(s, "innerHTML") || strings.Contains(s, "outerHTML") || strings.Contains(s, "insertAdjacentHTML")) {
			t.Errorf("app.js must not build DOM from HTML strings")
		}
	}
	idx, _ := fs.ReadFile(webFS, "web/index.html")
	for _, want := range []string{"app.css", "app.js", `rel="icon"`} {
		if !strings.Contains(string(idx), want) {
			t.Errorf("index.html does not reference %s", want)
		}
	}
	if strings.Contains(string(idx), "<script>") || strings.Contains(string(idx), " style=\"") {
		t.Error("index.html must not use inline script or style (CSP)")
	}
}

func TestStaticServed(t *testing.T) {
	_, srv := setup(t)
	for path, ctype := range map[string]string{"/": "text/html", "/app.css": "text/css", "/app.js": "text/javascript"} {
		code, b := do(t, "GET", srv.URL+path, "", nil)
		if code != 200 || len(b) == 0 {
			t.Errorf("%s: %d", path, code)
		}
		_ = ctype
	}
	if code, _ := do(t, "GET", srv.URL+"/web/index.html", "", nil); code != 404 {
		t.Errorf("unexpected path served: %d", code)
	}
}
