// GTA 6 Playtime shows the playtime stored in the GTA 6 save files the player gives it.
package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sync/atomic"
	"time"
)

//go:embed web
var web embed.FS

const maxSave = 64 << 20

// readHandler answers a posted save file with its playtime. Nothing is stored.
func readHandler(w http.ResponseWriter, r *http.Request) {
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxSave))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	save, err := parseSave(raw)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(save)
}

func main() {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	addr := listener.Addr().String()
	var windows, lastSeen atomic.Int64
	lastSeen.Store(time.Now().Add(50 * time.Second).Unix()) // time for the browser to start

	pages, _ := fs.Sub(web, "web")
	mux := http.NewServeMux()
	mux.Handle("GET /", http.FileServerFS(pages))
	mux.HandleFunc("POST /read", readHandler)
	settings, _ := os.UserConfigDir()
	saves := &folder{memory: filepath.Join(settings, "GTA 6 Playtime", "folder.txt"), choose: chooseFolder, cache: map[string]cachedSave{}}
	mux.HandleFunc("GET /folder", saves.get)
	mux.HandleFunc("POST /folder", saves.post)
	// The window holds this request open for as long as it exists.
	mux.HandleFunc("GET /open", func(w http.ResponseWriter, r *http.Request) {
		windows.Add(1)
		w.Header().Set("Content-Type", "text/event-stream")
		w.(http.Flusher).Flush()
		<-r.Context().Done()
		lastSeen.Store(time.Now().Unix())
		windows.Add(-1)
	})

	// Quit shortly after the last window closes.
	go func() {
		for range time.Tick(time.Second) {
			if windows.Load() == 0 && time.Now().Unix()-lastSeen.Load() > 10 {
				os.Exit(0)
			}
		}
	}()
	openWindow("http://" + addr)
	// Other websites must not reach the app: neither by posting to it nor through a domain that points to this PC.
	guarded := http.NewCrossOriginProtection().Handler(mux)
	http.Serve(listener, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != addr {
			http.Error(w, "wrong address", http.StatusForbidden)
			return
		}
		guarded.ServeHTTP(w, r)
	}))
}

// openWindow uses Edge or Chrome without browser controls, or else the default browser.
func openWindow(url string) {
	if os.Getenv("GTA6_PLAYTIME_NO_WINDOW") != "" { // for tests
		fmt.Println(url)
		return
	}
	for _, base := range []string{"ProgramFiles(x86)", "ProgramFiles", "LOCALAPPDATA"} {
		for _, app := range []string{`Microsoft\Edge\Application\msedge.exe`, `Google\Chrome\Application\chrome.exe`} {
			if exec.Command(filepath.Join(os.Getenv(base), app), "--app="+url, "--window-size=1120,820").Start() == nil {
				return
			}
		}
	}
	exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
}
