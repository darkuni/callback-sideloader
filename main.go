package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"sync"
	"time"
)

// version is set at build time via -ldflags "-X main.version=...".
var version = "dev"

type server struct {
	token     string
	workdir   string
	backupDir string

	mu    sync.Mutex
	phone *Phone
	host  string
	user  string
	pass  string

	subs map[chan string]struct{}
	slog sync.Mutex
}

func main() {
	noBrowser := false
	for _, a := range os.Args[1:] {
		if a == "-no-browser" || a == "--no-browser" {
			noBrowser = true
		}
	}

	wd, err := os.MkdirTemp("", "cbside-")
	if err != nil {
		log.Fatal(err)
	}

	s := &server{
		token:     randToken(),
		workdir:   wd,
		backupDir: backupBaseDir(),
		host:      "192.168.2.15",
		user:      "defaultuser",
		subs:      map[chan string]struct{}{},
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatal(err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	url := fmt.Sprintf("http://127.0.0.1:%d/#%s", port, s.token)

	mux := http.NewServeMux()
	mux.HandleFunc("/", s.handleIndex)
	mux.HandleFunc("/api/connect", s.guard(s.handleConnect))
	mux.HandleFunc("/api/install", s.guard(s.handleInstall))
	mux.HandleFunc("/api/apps", s.guard(s.handleApps))
	mux.HandleFunc("/api/uninstall", s.guard(s.handleUninstall))
	mux.HandleFunc("/api/log", s.handleLog) // token in query for EventSource
	mux.HandleFunc("/api/quit", s.guard(s.handleQuit))

	fmt.Printf("Callback Sideloader %s is running.\n", version)
	fmt.Println("Open this in your browser if it didn't open by itself:")
	fmt.Println("  " + url)

	srv := &http.Server{Handler: mux}
	go func() {
		if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()
	cleanup := func() { os.RemoveAll(wd) }
	go func() {
		<-quitCh
		time.Sleep(300 * time.Millisecond) // let the reply reach the page
		cleanup()
		os.Exit(0)
	}()
	open := func() {
		if !noBrowser {
			openBrowser(url)
		}
	}
	runUI(open, cleanup)
}

var (
	quitCh   = make(chan struct{})
	quitOnce sync.Once
)

func randToken() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func (s *server) guard(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Token") != s.token {
			http.Error(w, "bad token", http.StatusForbidden)
			return
		}
		h(w, r)
	}
}

func (s *server) pushLog(line string) {
	s.slog.Lock()
	defer s.slog.Unlock()
	for ch := range s.subs {
		select {
		case ch <- line:
		default:
		}
	}
}

func (s *server) handleIndex(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(indexHTML))
}

func (s *server) handleLog(w http.ResponseWriter, r *http.Request) {
	if r.URL.Query().Get("t") != s.token {
		http.Error(w, "bad token", http.StatusForbidden)
		return
	}
	fl, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "no streaming", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	ch := make(chan string, 256)
	s.slog.Lock()
	s.subs[ch] = struct{}{}
	s.slog.Unlock()
	defer func() {
		s.slog.Lock()
		delete(s.subs, ch)
		s.slog.Unlock()
	}()

	fmt.Fprintf(w, "data: connected\n\n")
	fl.Flush()
	tick := time.NewTicker(15 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case line := <-ch:
			b, _ := json.Marshal(line)
			fmt.Fprintf(w, "data: %s\n\n", b)
			fl.Flush()
		case <-tick.C:
			fmt.Fprintf(w, ": ping\n\n")
			fl.Flush()
		}
	}
}

type connectReq struct {
	Host, User, Password string
}

func (s *server) handleConnect(w http.ResponseWriter, r *http.Request) {
	var req connectReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, map[string]any{"ok": false, "error": "bad request"})
		return
	}
	if req.Host == "" {
		req.Host = "192.168.2.15"
	}
	if req.User == "" {
		req.User = "defaultuser"
	}
	s.mu.Lock()
	if s.phone != nil {
		s.phone.Close()
		s.phone = nil
	}
	s.mu.Unlock()

	s.pushLog("Connecting to " + req.User + "@" + req.Host + " ...")
	ph, err := Connect(req.Host, req.User, req.Password, nil, s.pushLog)
	if err != nil {
		s.pushLog("Connection failed: " + err.Error())
		writeJSON(w, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	// Prove it and grab a friendly name.
	name, _ := ph.Run("hostname 2>/dev/null; cat /etc/os-release 2>/dev/null | grep -m1 VERSION= | cut -d'\"' -f2")
	s.mu.Lock()
	s.phone, s.host, s.user, s.pass = ph, req.Host, req.User, req.Password
	s.mu.Unlock()
	s.pushLog("Connected. " + firstWords(name))
	writeJSON(w, map[string]any{"ok": true, "info": firstWords(name)})
}

func (s *server) handleInstall(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	ph := s.phone
	s.mu.Unlock()
	if ph == nil {
		writeJSON(w, map[string]any{"ok": false, "error": "connect to the phone first"})
		return
	}

	mr, err := r.MultipartReader()
	if err != nil {
		writeJSON(w, map[string]any{"ok": false, "error": "upload error: " + err.Error()})
		return
	}
	batchDir := filepath.Join(s.workdir, "batch-"+strconv.FormatInt(time.Now().UnixNano(), 36))
	os.MkdirAll(batchDir, 0o755)

	var files []dropped
	for {
		part, err := mr.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			writeJSON(w, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		if part.FormName() != "files" {
			part.Close()
			continue
		}
		name := filepath.Base(part.FileName())
		if name == "" || name == "." {
			part.Close()
			continue
		}
		dst := filepath.Join(batchDir, name)
		f, err := os.Create(dst)
		if err != nil {
			writeJSON(w, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		n, err := io.Copy(f, part)
		f.Close()
		part.Close()
		if err != nil {
			writeJSON(w, map[string]any{"ok": false, "error": "receiving " + name + ": " + err.Error()})
			return
		}
		files = append(files, dropped{name: name, path: dst, size: n})
	}
	if len(files) == 0 {
		writeJSON(w, map[string]any{"ok": false, "error": "no files received"})
		return
	}

	// Accept the request now; do the work in the background, logging as we go.
	writeJSON(w, map[string]any{"ok": true})
	go s.runBatch(ph, files, batchDir)
}

func (s *server) runBatch(ph *Phone, files []dropped, batchDir string) {
	defer os.RemoveAll(batchDir)
	jobs, notes, err := classify(files, batchDir)
	for _, n := range notes {
		s.pushLog("Note: " + n)
	}
	if err != nil {
		s.pushLog("Error: " + err.Error())
		s.pushLog("@@DONE@@")
		return
	}
	if len(jobs) == 0 {
		s.pushLog("Nothing installable in that drop.")
		s.pushLog("@@DONE@@")
		return
	}
	ok, fail := 0, 0
	for _, j := range jobs {
		s.pushLog(fmt.Sprintf("--- %s: %s ---", j.Kind, j.Label))
		if err := ph.Install(j); err != nil {
			s.pushLog("FAILED: " + err.Error())
			fail++
			continue
		}
		ok++
	}
	s.pushLog(fmt.Sprintf("Finished. %d installed, %d failed.", ok, fail))
	s.pushLog("@@DONE@@")
}

func (s *server) handleApps(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	ph := s.phone
	s.mu.Unlock()
	if ph == nil {
		writeJSON(w, map[string]any{"ok": false, "error": "connect to the phone first"})
		return
	}
	source := r.URL.Query().Get("source")
	if source == "" {
		source = "android"
	}
	s.pushLog("Getting installed " + source + " apps ...")
	apps, err := ph.ListApps(source)
	if err != nil {
		s.pushLog("Could not list apps: " + err.Error())
		writeJSON(w, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	s.pushLog(fmt.Sprintf("Found %d %s app(s).", len(apps), source))
	writeJSON(w, map[string]any{"ok": true, "apps": apps})
}

type uninstallReq struct {
	Apps   []App `json:"apps"`
	Backup bool  `json:"backup"`
}

func (s *server) handleUninstall(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	ph := s.phone
	s.mu.Unlock()
	if ph == nil {
		writeJSON(w, map[string]any{"ok": false, "error": "connect to the phone first"})
		return
	}
	var req uninstallReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.Apps) == 0 {
		writeJSON(w, map[string]any{"ok": false, "error": "nothing selected"})
		return
	}
	writeJSON(w, map[string]any{"ok": true})
	go func() {
		bdir := ""
		if req.Backup {
			bdir = filepath.Join(s.backupDir, time.Now().Format("20060102-150405"))
			s.pushLog("Backups will be saved under " + bdir)
		}
		ok, fail := ph.UninstallBatch(req.Apps, req.Backup, bdir)
		s.pushLog(fmt.Sprintf("Finished. %d removed, %d failed.", ok, fail))
		s.pushLog("@@DONE@@")
	}()
}

func (s *server) handleQuit(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]any{"ok": true})
	s.mu.Lock()
	if s.phone != nil {
		s.phone.Close()
	}
	s.mu.Unlock()
	quitOnce.Do(func() { close(quitCh) })
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func firstWords(s string) string {
	s = trimSpace(s)
	if s == "" {
		return "Callback connected."
	}
	return "Phone: " + s
}

func trimSpace(s string) string {
	out := ""
	for _, ln := range splitLines(s) {
		ln = stripCR(ln)
		if ln != "" {
			if out != "" {
				out += " / "
			}
			out += ln
		}
	}
	return out
}

func splitLines(s string) []string {
	var r []string
	cur := ""
	for _, c := range s {
		if c == '\n' {
			r = append(r, cur)
			cur = ""
		} else {
			cur += string(c)
		}
	}
	r = append(r, cur)
	return r
}
func stripCR(s string) string {
	for len(s) > 0 && (s[len(s)-1] == '\r' || s[len(s)-1] == ' ') {
		s = s[:len(s)-1]
	}
	for len(s) > 0 && s[0] == ' ' {
		s = s[1:]
	}
	return s
}

// backupBaseDir is a "CallbackSideloader-backups" folder next to the running
// executable, falling back to the working directory.
func backupBaseDir() string {
	if exe, err := os.Executable(); err == nil {
		return filepath.Join(filepath.Dir(exe), "CallbackSideloader-backups")
	}
	return "CallbackSideloader-backups"
}

func openBrowser(url string) {
	var cmd string
	var args []string
	switch runtime.GOOS {
	case "windows":
		cmd, args = "rundll32", []string{"url.dll,FileProtocolHandler", url}
	case "darwin":
		cmd, args = "open", []string{url}
	default:
		cmd, args = "xdg-open", []string{url}
	}
	_ = exec.Command(cmd, args...).Start()
}
