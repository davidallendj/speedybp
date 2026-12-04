package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLocalHotReload(t *testing.T) {
	root := t.TempDir()
	s := New("")
	s.RootPath = root
	write := func(name, content string) {
		t.Helper()
		// Replace the file the same way many editors save.
		tmp := filepath.Join(root, ".edit")
		if err := os.WriteFile(tmp, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(tmp, filepath.Join(root, name)); err != nil {
			t.Fatal(err)
		}
	}
	write("hello.md", "# Original")
	handler, site, err := s.routes()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		site.watch(ctx, 10*time.Millisecond)
	}()
	t.Cleanup(func() {
		cancel()
		<-done
	})
	get := func(path string) *httptest.ResponseRecorder {
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, httptest.NewRequest(http.MethodGet, path, nil))
		return res
	}
	await := func(path string, status int, text string) {
		t.Helper()
		deadline := time.Now().Add(3 * time.Second)
		for {
			res := get(path)
			if res.Code == status && strings.Contains(res.Body.String(), text) {
				if res.Header().Get("Cache-Control") != "no-cache" {
					t.Fatalf("missing cache revalidation for %s", path)
				}
				return
			}
			if time.Now().After(deadline) {
				t.Fatalf("GET %s: got %d %q, want %d containing %q", path, res.Code, res.Body.String(), status, text)
			}
			time.Sleep(10 * time.Millisecond)
		}
	}
	await("/hello", 200, "Original")
	write("hello.md", "# Modified")
	await("/hello", 200, "Modified")

	write("new.md", "# Added")
	await("/new", 200, "Added")
	if err := os.Rename(filepath.Join(root, "new.md"), filepath.Join(root, "moved.md")); err != nil {
		t.Fatal(err)
	}
	await("/moved", 200, "Added")
	await("/new", 404, "")
	if err := os.Remove(filepath.Join(root, "moved.md")); err != nil {
		t.Fatal(err)
	}
	await("/moved", 404, "")
}

func TestLocalInvalidReloadKeepsSnapshot(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "hello.md")
	if err := os.WriteFile(file, []byte("# Original"), 0o600); err != nil {
		t.Fatal(err)
	}
	site, err := newLocalSite(root, "", defaultMaxPostBytes)
	if err != nil {
		t.Fatal(err)
	}
	before := site.current.Load()
	unchanged, changed, err := site.load(*before)
	if err != nil || changed {
		t.Fatalf("unchanged scan: changed=%v, err=%v", changed, err)
	}
	if &unchanged.pages["/hello"].html[0] != &before.pages["/hello"].html[0] {
		t.Fatal("unchanged page was rendered again")
	}

	if err := os.WriteFile(file, []byte("---\ntitle: [\n---\n# Broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := site.reload(); err == nil {
		t.Fatal("invalid Markdown frontmatter should fail the reload")
	}
	res := httptest.NewRecorder()
	site.serveHTTP(res, httptest.NewRequest(http.MethodGet, "/hello", nil))
	if res.Code != 200 || !strings.Contains(res.Body.String(), "Original") {
		t.Fatalf("last valid page not available: %d %s", res.Code, res.Body.String())
	}
	if err := os.WriteFile(file, []byte("# Recovered"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := site.reload(); err != nil {
		t.Fatal(err)
	}
	res = httptest.NewRecorder()
	site.serveHTTP(res, httptest.NewRequest(http.MethodGet, "/hello", nil))
	if res.Code != 200 || !strings.Contains(res.Body.String(), "Recovered") {
		t.Fatalf("fixed page not available: %d %s", res.Code, res.Body.String())
	}
}
