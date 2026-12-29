package server

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func read(t *testing.T, elem ...string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(elem...))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func exists(elem ...string) bool {
	_, err := os.Lstat(filepath.Join(elem...))
	return err == nil
}

// --- hidden files ---------------------------------------------------------

func hiddenTree(t *testing.T) (*Server, string) {
	t.Helper()
	srv, dir := newTestServer(t)
	mustWrite(t, filepath.Join(dir, ".env"), "SECRET=1")
	mustWrite(t, filepath.Join(dir, ".git", "config"), "secret")
	mustWrite(t, filepath.Join(dir, "guide", ".draft.md"), "# Draft")
	return srv, dir
}

func TestHiddenFilesNotServed(t *testing.T) {
	srv, _ := hiddenTree(t)
	for _, target := range []string{
		"/.env", "/file?path=.env", "/.git/config", "/file?path=.git/config",
		"/.git/", "/raw?path=guide/.draft.md", "/guide/.draft.md",
	} {
		if rec := get(t, srv, target); rec.Code != http.StatusNotFound {
			t.Errorf("%s: status %d, want 404", target, rec.Code)
		}
	}
	for _, target := range []string{"/api/tree", "/api/poll"} {
		if body := get(t, srv, target).Body.String(); strings.Contains(body, "draft") {
			t.Errorf("%s lists a hidden file: %s", target, body)
		}
	}
}

func TestBuildSkipsHiddenFiles(t *testing.T) {
	srv, _ := hiddenTree(t)
	out := t.TempDir()
	if err := srv.BuildStatic(out); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{".env", ".git", "guide/.draft.md.html"} {
		if exists(out, name) {
			t.Errorf("build published hidden %s", name)
		}
	}
}

// Only names below the root count: a root that is itself hidden still works.
func TestHiddenRootServed(t *testing.T) {
	dir := filepath.Join(t.TempDir(), ".notes")
	mustWrite(t, filepath.Join(dir, "a.md"), "# A")
	srv, err := NewServer(Options{Dir: dir})
	if err != nil {
		t.Fatal(err)
	}
	if body := get(t, srv, "/api/poll").Body.String(); !strings.Contains(body, "a.md") {
		t.Errorf("poll lost the docs of a hidden root: %s", body)
	}
}
