package main

import (
	"bytes"
	"context"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestGUIFlagErrors(t *testing.T) {
	for _, args := range [][]string{{"gui", "--port", "70000"}, {"gui", "extra"}, {"gui", "--dir", "/definitely/not/here", "--no-open"}} {
		if code, _, _ := exec(t, args...); code == 0 {
			t.Errorf("%v should fail", args)
		}
	}
}

func TestGUIServes(t *testing.T) {
	isRunning = func() (bool, string) { return false, "" }
	var opened []string
	openBrowser = func(u string) error { opened = append(opened, u); return nil }
	defer func() { openBrowser = defaultOpenBrowser }()
	d := demoDir(t)

	ctx, cancel := context.WithCancel(context.Background())
	urlCh := make(chan string, 1)
	done := make(chan error, 1)
	var out, errw bytes.Buffer
	go func() {
		done <- cmdGUI(ctx, []string{"--dir", d}, &out, &errw, func(u string) { urlCh <- u })
	}()
	var raw string
	select {
	case raw = <-urlCh:
	case err := <-done:
		t.Fatalf("gui exited early: %v %s", err, errw.String())
	case <-time.After(5 * time.Second):
		t.Fatal("timeout waiting for gui")
	}
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	host, _, _ := net.SplitHostPort(u.Host)
	if host != "127.0.0.1" {
		t.Fatalf("must bind 127.0.0.1, got %q", u.Host)
	}
	tok := strings.TrimPrefix(u.Fragment, "token=")
	if len(tok) < 32 || tok == u.Fragment {
		t.Fatalf("token missing from URL fragment: %q", raw)
	}
	if len(opened) != 1 || opened[0] != raw {
		t.Fatalf("browser not opened with the URL: %v", opened)
	}
	req, _ := http.NewRequest("GET", "http://"+u.Host+"/api/scan", nil)
	if resp, err := http.DefaultClient.Do(req); err != nil || resp.StatusCode != 401 {
		t.Fatalf("no token should be 401: %v %v", resp, err)
	}
	req.Header.Set("X-Token", tok)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 || !strings.Contains(string(b), "Demo Console One") {
		t.Fatalf("scan: %d %s", resp.StatusCode, b)
	}
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("gui did not stop")
	}
}

func TestGUINoOpen(t *testing.T) {
	isRunning = func() (bool, string) { return false, "" }
	called := false
	openBrowser = func(string) error { called = true; return nil }
	defer func() { openBrowser = defaultOpenBrowser }()
	ctx, cancel := context.WithCancel(context.Background())
	ready := make(chan string, 1)
	done := make(chan error, 1)
	go func() {
		done <- cmdGUI(ctx, []string{"--dir", demoDir(t), "--no-open"}, io.Discard, io.Discard, func(u string) { ready <- u })
	}()
	<-ready
	cancel()
	<-done
	if called {
		t.Fatal("--no-open must not open a browser")
	}
}
