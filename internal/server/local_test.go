package server_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"git.towk2.me/towk/speedybp/internal/server"
)

func TestServeLocalMarkdown(t *testing.T) {
	root := t.TempDir()
	writeLocalFile(t, root, "index.md", "# Welcome\n\n[Read the blog](/posts/)")
	writeLocalFile(t, root, "posts/index.md", "# Posts\n\n[Read hello](hello)")
	writeLocalFile(t, root, "posts/hello.md", "---\ntitle: Hidden metadata\nid: not-the-route\n---\n# Hello\n\n**Rendered**\n\n<script>alert(1)</script>")
	writeLocalFile(t, root, "posts/Go & HTML.MD", "# Spaces and punctuation")
	writeLocalFile(t, root, "other.txt", "not public")
	writeLocalFile(t, root, ".draft.md", "# Draft")
	writeLocalFile(t, root, "posts/.private/draft.md", "# Private")
	writeLocalFile(t, root, "blogs/local.md", "# Reserved")
	writeLocalFile(t, root, "status.md", "# Reserved")
	outside := t.TempDir()
	writeLocalFile(t, outside, "secret.md", "# Outside root")
	t.Run("symlinks are ignored", func(t *testing.T) {
		if err := os.Symlink(filepath.Join(outside, "secret.md"), filepath.Join(root, "symlink.md")); err != nil {
			t.Skipf("cannot create symlink: %v", err)
		}
		if err := os.Symlink(outside, filepath.Join(root, "linked-dir")); err != nil {
			t.Skipf("cannot create symlink: %v", err)
		}
		s := server.New("")
		s.RootPath = root
		routes := routesForTest(t, s)
		localRequest(t, routes, http.MethodGet, "/symlink", 404)
		localRequest(t, routes, http.MethodGet, "/linked-dir/secret", 404)
	})

	s := server.New("")
	s.RootPath = root
	routes := routesForTest(t, s)
	for _, tc := range []struct{ url, text string }{
		{"/", `<h1 id="welcome">Welcome</h1>`},
		{"/posts/", `href="hello"`},
		{"/posts/hello", "<strong>Rendered</strong>"},
		{"/posts/Go%20%26%20HTML", "Spaces and punctuation"},
	} {
		t.Run(tc.url, func(t *testing.T) {
			res := localRequest(t, routes, http.MethodGet, tc.url, 200)
			if got := res.Header().Get("Content-Type"); got != "text/html; charset=utf-8" {
				t.Fatalf("Content-Type = %q", got)
			}
			if html := res.Body.String(); !strings.Contains(html, tc.text) ||
				strings.Contains(html, "Hidden metadata") || strings.Contains(html, "<script") {
				t.Fatalf("unexpected HTML: %s", html)
			}
		})
	}
	for _, url := range []string{"/posts/hello.md", "/posts/not-the-route", "/other.txt", "/.draft", "/posts/.private/draft", "/blogs/local"} {
		localRequest(t, routes, http.MethodGet, url, 404)
	}
	if res := localRequest(t, routes, http.MethodGet, "/status", 200); res.Body.Len() != 0 {
		t.Fatal("local page replaced health endpoint")
	}
	if res := localRequest(t, routes, http.MethodGet, "/posts?key=value", 308); res.Header().Get("Location") != "/posts/?key=value" {
		t.Fatalf("Location = %q", res.Header().Get("Location"))
	}
	if res := localRequest(t, routes, http.MethodHead, "/posts/hello", 200); res.Body.Len() != 0 {
		t.Fatal("HEAD returned a body")
	}
	if res := localRequest(t, routes, http.MethodPost, "/posts/hello", 405); res.Header().Get("Allow") != "GET, HEAD" {
		t.Fatalf("Allow = %q", res.Header().Get("Allow"))
	}

	writeLocalFile(t, root, "posts/hello.md", "# Changed")
	if res := localRequest(t, routes, http.MethodGet, "/posts/hello", 200); !strings.Contains(res.Body.String(), "<strong>Rendered</strong>") {
		t.Fatal("serving process did not keep the startup snapshot")
	}
	restarted := routesForTest(t, s)
	if res := localRequest(t, restarted, http.MethodGet, "/posts/hello", 200); !strings.Contains(res.Body.String(), "Changed") {
		t.Fatal("restart did not pick up the edit")
	}

	s.StoreOnly = true
	storeOnly := routesForTest(t, s)
	localRequest(t, storeOnly, http.MethodGet, "/posts/hello", 404)
	localRequest(t, storeOnly, http.MethodGet, "/blogs", 200)
}

func TestInvalidLocalBlog(t *testing.T) {
	for _, tc := range []struct {
		name, wantError string
		setup           func(*testing.T, string) string
	}{
		{"missing root", "no such file", func(t *testing.T, root string) string {
			return filepath.Join(root, "absent")
		}},
		{"route collision", "both map to /posts", func(t *testing.T, root string) string {
			writeLocalFile(t, root, "posts.md", "# Posts")
			writeLocalFile(t, root, "posts/index.md", "# Posts")
			return root
		}},
		{"large page", "exceeds 10 MiB", func(t *testing.T, root string) string {
			writeLocalFile(t, root, "large.md", strings.Repeat("x", (10<<20)+1))
			return root
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := server.New("")
			s.RootPath = tc.setup(t, t.TempDir())
			if _, err := s.Routes(); err == nil || !strings.Contains(err.Error(), tc.wantError) {
				t.Fatalf("expected error containing %q, got %v", tc.wantError, err)
			}
		})
	}
}

func writeLocalFile(t *testing.T, root, name, contents string) {
	t.Helper()
	filename := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(filename), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filename, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
}

func localRequest(t *testing.T, handler http.Handler, method, path string, status int) *httptest.ResponseRecorder {
	t.Helper()
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, httptest.NewRequest(method, path, nil))
	if res.Code != status {
		t.Fatalf("%s %s: got %d, want %d (%s)", method, path, res.Code, status, res.Body.String())
	}
	return res
}
