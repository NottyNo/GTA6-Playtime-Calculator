package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
)

var errCancelled = errors.New("no folder chosen")

// folderAnswer is what the page gets to know about the remembered folder.
type folderAnswer struct {
	Path    string   `json:"path"`    // empty when no folder is remembered
	Missing bool     `json:"missing"` // the folder was moved or deleted
	Saves   []Save   `json:"saves"`
	Failed  []string `json:"failed"`
}

type cachedSave struct {
	changed time.Time
	size    int64
	save    Save
}

// folder reads the saves in the folder the player chose and remembers that folder in a small text file.
type folder struct {
	memory string                 // path of that text file
	choose func() (string, error) // shows the folder dialog
	mu     sync.Mutex
	cache  map[string]cachedSave
}

// get answers with the saves in the remembered folder.
func (f *folder) get(w http.ResponseWriter, r *http.Request) {
	path, _ := os.ReadFile(f.memory) // no file yet means no folder yet
	f.answer(w, r, string(path))
}

// post lets the player choose a folder, and remembers it if it holds saves.
func (f *folder) post(w http.ResponseWriter, r *http.Request) {
	path, err := f.choose()
	if errors.Is(err, errCancelled) {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if err != nil { // the page then uses the browser's own dialog
		http.Error(w, err.Error(), http.StatusNotImplemented)
		return
	}
	if f.answer(w, r, path) {
		// Not remembering is no reason to fail: the saves are on screen.
		if err := os.MkdirAll(filepath.Dir(f.memory), 0o755); err == nil {
			os.WriteFile(f.memory, []byte(path), 0o644)
		}
	}
}

func (f *folder) answer(w http.ResponseWriter, r *http.Request, path string) (found bool) {
	a := folderAnswer{Path: path, Saves: []Save{}, Failed: []string{}}
	if path != "" {
		if info, err := os.Stat(path); err != nil || !info.IsDir() {
			a.Missing = true
		} else {
			f.read(r.Context(), &a)
		}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(a)
	return len(a.Saves) > 0
}

func (f *folder) read(ctx context.Context, a *folderAnswer) {
	f.mu.Lock()
	defer f.mu.Unlock()
	filepath.WalkDir(a.Path, func(path string, d fs.DirEntry, err error) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil || !d.Type().IsRegular() {
			return nil // skip what can't be opened
		}
		info, err := d.Info()
		if err != nil || info.Size() < headerSize || info.Size() > maxSave {
			return nil
		}
		if c, ok := f.cache[path]; ok && c.size == info.Size() && c.changed.Equal(info.ModTime()) {
			a.Saves = append(a.Saves, c.save)
			return nil
		}
		save, err := readSaveFile(path)
		if err == nil {
			f.cache[path] = cachedSave{info.ModTime(), info.Size(), save}
			a.Saves = append(a.Saves, save)
		} else if !errors.Is(err, errNotStory) {
			name, _ := filepath.Rel(a.Path, path)
			a.Failed = append(a.Failed, fmt.Sprintf("%s: %v", name, err))
		}
		return nil
	})
}

func readSaveFile(path string) (Save, error) {
	file, err := os.Open(path)
	if err != nil {
		return Save{}, errNotStory // can't tell what it is
	}
	defer file.Close()
	start := make([]byte, 4) // other files can be large, so look before reading all of it
	if _, err := file.Read(start); err != nil || string(start) != "ASAV" {
		return Save{}, errNotStory
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return Save{}, err
	}
	return parseSave(raw)
}
