// Package gui provides a minimal UI for enginetoo. The UI is the same embedded
// HTML/JS in both native-window and browser modes, talking to the local Server.
package gui

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os/exec"
	"runtime"
	"sync"
	"time"

	"github.com/Cd1s/EngineX-OS/pkg/rbconvert"
)

//go:embed index.html
var assets embed.FS

type status struct {
	Running  bool               `json:"running"`
	Progress rbconvert.Progress `json:"progress"`
	Message  string             `json:"message,omitempty"`
	Error    string             `json:"error,omitempty"`
	Result   *rbconvert.Result  `json:"result,omitempty"`
}

type convertRequest struct {
	Drive int `json:"drive"`
	Kind  int `json:"kind"`
}

// runConvert is a variable so tests can drive the UI without a real USB stick.
var runConvert = rbconvert.Convert

type Server struct {
	mu       sync.Mutex
	st       status
	cancel   context.CancelFunc
	onQuit   func()
	discover func() []rbconvert.Drive
}

func New(onQuit func()) *Server {
	return &Server{onQuit: onQuit, discover: rbconvert.DiscoverDrives}
}

// RunBrowser starts the local UI server, opens it in the default browser, and
// blocks until the user closes the page (or the server is stopped).
func RunBrowser() error {
	s := New(nil)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	url := "http://" + ln.Addr().String() + "/"
	srv := &http.Server{Handler: s.Handler(), ReadHeaderTimeout: 5 * time.Second}
	s.onQuit = func() {
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			_ = srv.Shutdown(ctx)
		}()
	}
	fmt.Println("enginetoo GUI:", url)
	if err := openBrowser(url); err != nil {
		fmt.Println("Could not open a browser automatically; open the URL above manually.")
	}
	err = srv.Serve(ln)
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

// Stop cancels any in-flight conversion when the window is closing.
func (s *Server) Stop() {
	s.mu.Lock()
	cancel := s.cancel
	s.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.index)
	mux.HandleFunc("/api/drives", s.drives)
	mux.HandleFunc("/api/status", s.getStatus)
	mux.HandleFunc("/api/convert", s.startConvert)
	mux.HandleFunc("/api/cancel", s.cancelConvert)
	mux.HandleFunc("/api/quit", s.quit)
	return mux
}

func (s *Server) index(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	body, err := assets.ReadFile("index.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(body)
}

func (s *Server) drives(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, map[string]any{
		"drives":  s.discover(),
		"running": s.isRunning(),
	})
}

func (s *Server) getStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	s.mu.Lock()
	st := s.st
	s.mu.Unlock()
	writeJSON(w, st)
}

func (s *Server) startConvert(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req convertRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	drives := s.discover()
	if req.Drive < 0 || req.Drive >= len(drives) || req.Kind < 0 || req.Kind >= len(drives[req.Drive].Sources) {
		http.Error(w, "selected drive or database type is no longer available", http.StatusBadRequest)
		return
	}
	drive, source := drives[req.Drive], drives[req.Drive].Sources[req.Kind]

	s.mu.Lock()
	if s.st.Running {
		s.mu.Unlock()
		http.Error(w, "a conversion is already running", http.StatusConflict)
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.cancel = cancel
	s.st = status{Running: true, Progress: rbconvert.Progress{Stage: "Starting", Percent: 0}}
	s.mu.Unlock()

	go func() {
		res, err := runConvert(ctx, rbconvert.Options{
			Drive:  drive.Path,
			Source: source.Kind,
			Progress: func(p rbconvert.Progress) {
				s.mu.Lock()
				s.st.Progress = p
				s.mu.Unlock()
			},
		})
		s.mu.Lock()
		s.st.Running = false
		s.cancel = nil
		s.st.Result = nil
		s.st.Error = ""
		s.st.Message = ""
		if err != nil {
			if ctx.Err() != nil {
				s.st.Message = "Conversion cancelled."
			} else {
				s.st.Error = err.Error()
			}
		} else {
			s.st.Result = &res
			s.st.Message = fmt.Sprintf("Done: %d tracks, %d playlists, %d artwork, %d overviews.", res.Tracks, res.Playlists, res.Artwork, res.Overviews)
		}
		s.mu.Unlock()
		cancel()
	}()

	writeJSON(w, map[string]bool{"ok": true})
}

func (s *Server) cancelConvert(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	s.mu.Lock()
	cancel := s.cancel
	s.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	writeJSON(w, map[string]bool{"ok": true})
}

func (s *Server) quit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, map[string]bool{"ok": true})
	if s.onQuit != nil {
		s.onQuit()
	}
}

func (s *Server) isRunning() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.st.Running
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(v)
}

func openBrowser(url string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}
