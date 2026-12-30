package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	osexec "os/exec"
	"runtime"
	"strconv"
	"time"

	"github.com/lordciber12/retroarch-playlist-doctor/internal/detect"
	"github.com/lordciber12/retroarch-playlist-doctor/internal/gui"
)

// openBrowser is replaced in tests.
var openBrowser = defaultOpenBrowser

// defaultOpenBrowser makes a best-effort attempt to open url in the default browser.
func defaultOpenBrowser(url string) error {
	var cmd *osexec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = osexec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = osexec.Command("open", url)
	default:
		cmd = osexec.Command("xdg-open", url)
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}

func newToken() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// cmdGUI serves the local web interface on 127.0.0.1 until ctx is cancelled.
// ready, if not nil, is called with the full URL once the server is listening.
func cmdGUI(ctx context.Context, args []string, out, errw io.Writer, ready func(url string)) error {
	fs := newFlags("gui", errw)
	dir := fs.String("dir", "", "RetroArch config directory (default: auto-detect)")
	port := fs.Int("port", 0, "TCP port on 127.0.0.1 (default: a random free port)")
	noOpen := fs.Bool("no-open", false, "do not try to open the browser")
	if err := parse(fs, args); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		return usageError{fmt.Errorf("unexpected argument %q", fs.Arg(0))}
	}
	if *port < 0 || *port > 65535 {
		return usageError{errors.New("--port must be between 0 and 65535")}
	}
	cfg := gui.Config{Version: Version, Running: isRunning}
	if d, err := detect.Find(*dir, detect.CurrentEnv()); err != nil {
		if *dir != "" {
			return err
		}
		// Nothing found: still start, so "Try with demo data" is available.
		cfg.DirError = err
		fmt.Fprintln(errw, "Note:", err)
	} else {
		cfg.Dir = d.Root
	}
	token, err := newToken()
	if err != nil {
		return err
	}
	cfg.Token = token
	ln, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(*port)))
	if err != nil {
		return err
	}
	app := gui.NewApp(cfg)
	defer app.Close()
	srv := &http.Server{Handler: app, ReadHeaderTimeout: 10 * time.Second}
	// The token is in the URL fragment: browsers do not send it to the server;
	// the page reads it and sends it back in the X-Token header.
	url := fmt.Sprintf("http://%s/#token=%s", ln.Addr().String(), token)
	fmt.Fprintf(out, "RetroArch Playlist Doctor GUI: %s\nPress Ctrl+C to stop.\n", url)
	if ready != nil {
		ready(url)
	}
	if !*noOpen {
		if err := openBrowser(url); err != nil {
			fmt.Fprintln(errw, "Could not open the browser automatically; open the URL above yourself.")
		}
	}
	done := make(chan error, 1)
	go func() { done <- srv.Serve(ln) }()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
	}
	sctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_ = srv.Shutdown(sctx)
	return nil
}
