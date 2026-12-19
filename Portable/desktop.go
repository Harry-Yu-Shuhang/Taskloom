//go:build desktop

// Taskloom desktop bridge. All assets are embedded. No outbound requests.
package main

import (
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

//go:embed bundle/Web bundle/Builtins
var resources embed.FS

func localWindow(link string) error {
	if runtime.GOOS == "windows" {
		for _, root := range []string{"ProgramFiles(x86)", "ProgramFiles", "LOCALAPPDATA"} {
			prefix := os.Getenv(root)
			if !filepath.IsAbs(prefix) {
				continue
			}
			for _, app := range []string{"Microsoft/Edge/Application/msedge.exe", "Google/Chrome/Application/chrome.exe"} {
				name := filepath.Join(prefix, app)
				if _, err := os.Stat(name); err == nil {
					return exec.Command(name, "--app="+link, "--window-size=1260,876").Start()
				}
			}
		}
		return exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", link).Start()
	}
	if runtime.GOOS == "darwin" {
		return exec.Command("open", link).Start()
	}
	for _, app := range []string{"google-chrome", "chromium", "chromium-browser", "microsoft-edge"} {
		if name, err := exec.LookPath(app); err == nil {
			return exec.Command(name, "--app="+link, "--window-size=1260,876").Start()
		}
	}
	return exec.Command("xdg-open", link).Start()
}

func reveal(path string) error {
	name := "xdg-open"
	if runtime.GOOS == "windows" {
		name = "explorer.exe"
	} else if runtime.GOOS == "darwin" {
		name = "open"
	}
	return exec.Command(name, path).Start()
}

func handler(s *store, host, token string, last *atomic.Int64) http.Handler {
	root, _ := fs.Sub(resources, "bundle/Web")
	files := http.FileServer(http.FS(root))
	var lock sync.Mutex
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if r.Host != host {
			http.Error(w, "Invalid host", 403)
			return
		}
		if r.URL.Path != "/rpc" {
			if r.Method != "GET" || strings.Contains(r.URL.Path, "..") {
				http.NotFound(w, r)
				return
			}
			files.ServeHTTP(w, r)
			return
		}
		if r.Method != "POST" || r.Header.Get("Origin") != "http://"+host || r.Header.Get("X-Taskloom") != token || r.Header.Get("Content-Type") != "application/json" {
			http.Error(w, "Forbidden", 403)
			return
		}
		last.Store(time.Now().Unix())
		var body map[string]any
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 9<<20)).Decode(&body); err != nil {
			http.Error(w, "Invalid request", 400)
			return
		}
		op, _ := body["op"].(string)
		lock.Lock()
		defer lock.Unlock()
		var value any = true
		var err error
		switch op {
		case "ping":
		case "reveal":
			var path string
			if path, err = s.revealPath(body); err == nil {
				err = reveal(path)
			}
		case "start", "scan", "save", "preview", "apply", "undo":
			value, err = s.handle(op, body)
			if op == "start" && err == nil {
				if v, ok := value.(map[string]any); ok {
					v["systemLanguages"] = systemLanguages()
				}
			}
		default:
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err != nil {
			json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"result": value})
	})
}

func run() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	folder := filepath.Join(base, "Taskloom")
	builtin, err := installSkills(folder)
	if err != nil {
		return err
	}
	store := newStore(home, folder, builtin)
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return err
	}
	defer listener.Close()
	key := make([]byte, 32)
	if _, err = io.ReadFull(rand.Reader, key); err != nil {
		return err
	}
	token := hex.EncodeToString(key)
	host := listener.Addr().String()
	link := "http://" + host + "/#" + token
	var last atomic.Int64
	last.Store(time.Now().Unix())
	server := http.Server{Handler: handler(store, host, token, &last), ReadHeaderTimeout: 4 * time.Second, ReadTimeout: 12 * time.Second, WriteTimeout: 20 * time.Second, IdleTimeout: 15 * time.Second}
	go func() {
		for range time.Tick(30 * time.Second) {
			if time.Now().Unix()-last.Load() > 300 {
				server.Close()
				return
			}
		}
	}()
	if os.Getenv("TASKLOOM_NO_OPEN") == "1" || localWindow(link) != nil {
		fmt.Println("Open this private link on this computer:", link)
	}
	err = server.Serve(listener)
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
