package main

import (
	"encoding/json"
	"errors"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestFolder(t *testing.T) {
	saves, empty := t.TempDir(), t.TempDir()
	write := func(name string, data []byte) {
		os.MkdirAll(filepath.Dir(filepath.Join(saves, name)), 0o755)
		if err := os.WriteFile(filepath.Join(saves, name), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("SARC0015/v1/0", fakeSave())
	write("cut/0", fakeSave()[:500])
	write("notes.txt", make([]byte, 1000))

	var chosen string
	var chooseErr error
	memory := filepath.Join(t.TempDir(), "app", "folder.txt")
	start := func() *folder {
		return &folder{memory: memory, cache: map[string]cachedSave{}, choose: func() (string, error) { return chosen, chooseErr }}
	}
	f := start()
	ask := func(method string, code int) (a folderAnswer) {
		t.Helper()
		w, r := httptest.NewRecorder(), httptest.NewRequest(method, "/folder", nil)
		if method == "GET" {
			f.get(w, r)
		} else {
			f.post(w, r)
		}
		if w.Code != code {
			t.Fatalf("got %d, want %d", w.Code, code)
		}
		if code == 200 {
			if err := json.Unmarshal(w.Body.Bytes(), &a); err != nil {
				t.Fatal(err)
			}
		}
		return a
	}

	if a := ask("GET", 200); a.Path != "" || a.Missing {
		t.Fatalf("first start: %+v", a)
	}
	chosen = saves
	if a := ask("POST", 200); len(a.Saves) != 1 || len(a.Failed) != 1 {
		t.Fatalf("chosen: %+v", a)
	}
	// None of these may replace the remembered folder.
	chosen = empty
	if a := ask("POST", 200); len(a.Saves) != 0 {
		t.Fatalf("empty folder: %+v", a)
	}
	chooseErr = errCancelled
	ask("POST", 204)
	chooseErr = errors.ErrUnsupported
	ask("POST", 501)

	f = start()
	if a := ask("GET", 200); a.Path != saves || len(a.Saves) != 1 {
		t.Fatalf("next start: %+v", a)
	}
	write("SARC0000/v1/0", fakeSave())
	if a := ask("GET", 200); len(a.Saves) != 2 {
		t.Fatalf("new save: %+v", a)
	}
	os.RemoveAll(saves)
	if a := ask("GET", 200); !a.Missing || a.Path != saves {
		t.Fatalf("deleted folder: %+v", a)
	}
}
