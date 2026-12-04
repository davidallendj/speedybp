package server

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLocalTheme(t *testing.T) {
	s := New("")
	s.RootPath = t.TempDir()
	write := func(name, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(s.RootPath, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("index.md", "---\ntitle: 'A <b>title</b>'\n---\n# Welcome\n\n**Hello**")
	write("theme.css", "main { color: green; }")
	write("private.css", "body { color: red; }")

	request := func(h http.Handler, method, path string, status int) *httptest.ResponseRecorder {
		t.Helper()
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(method, path, nil))
		if w.Code != status {
			t.Fatalf("%s %s: got %d, want %d (%s)", method, path, w.Code, status, w.Body.String())
		}
		return w
	}
	plain, err := s.Routes()
	if err != nil {
		t.Fatal(err)
	}
	if w := request(plain, "GET", "/", 200); strings.Contains(w.Body.String(), "<html") {
		t.Fatal("plain page was wrapped")
	}
	request(plain, "GET", localThemeURL, 404)

	s.Stylesheet = "theme.css"
	themed, site, err := s.routes()
	if err != nil {
		t.Fatal(err)
	}
	page := request(themed, "GET", "/", 200)
	for _, text := range []string{
		`<title>A &lt;b&gt;title&lt;/b&gt;</title>`,
		`<link rel="stylesheet" href="` + syntaxCSSURL + `">`,
		`<link rel="stylesheet" href="` + localThemeURL + `">`,
		`<strong>Hello</strong>`,
	} {
		if !strings.Contains(page.Body.String(), text) {
			t.Fatalf("themed page missing %q", text)
		}
	}
	if got := page.Header().Get("Content-Security-Policy"); got != htmlContentPolicy+"; style-src 'self'" {
		t.Fatalf("unexpected CSP: %s", got)
	}
	css := request(themed, "GET", localThemeURL, 200)
	if css.Header().Get("Content-Type") != "text/css; charset=utf-8" || !strings.Contains(css.Body.String(), "green") {
		t.Fatalf("unexpected stylesheet: %s %s", css.Header().Get("Content-Type"), css.Body.String())
	}
	syntax := request(plain, "GET", syntaxCSSURL, 200)
	if syntax.Header().Get("Content-Type") != "text/css; charset=utf-8" || !strings.Contains(syntax.Body.String(), ".sbp-chroma") {
		t.Fatal("built-in syntax stylesheet is not available to fragment clients")
	}
	request(themed, "GET", "/theme.css", 404)
	request(themed, "GET", "/_speedybp/private.css", 404)
	request(themed, "POST", localThemeURL, 405)
	if w := request(themed, "HEAD", localThemeURL, 200); w.Body.Len() != 0 {
		t.Fatal("stylesheet HEAD returned a body")
	}

	write("theme.css", "main { color: blue; }")
	if err := site.reload(); err != nil {
		t.Fatal(err)
	}
	if w := request(themed, "GET", localThemeURL, 200); !strings.Contains(w.Body.String(), "blue") {
		t.Fatalf("CSS did not reload: %s", w.Body.String())
	}
	if err := os.Remove(filepath.Join(s.RootPath, "theme.css")); err != nil {
		t.Fatal(err)
	}
	if err := site.reload(); err == nil {
		t.Fatal("reload accepted missing stylesheet")
	}
	if w := request(themed, "GET", localThemeURL, 200); !strings.Contains(w.Body.String(), "blue") {
		t.Fatalf("previous CSS not available: %s", w.Body.String())
	}
	if err := os.Symlink(filepath.Join(s.RootPath, "private.css"), filepath.Join(s.RootPath, "theme.css")); err == nil {
		if _, err := s.Routes(); err == nil {
			t.Fatal("accepted a symlink as the stylesheet")
		}
	}
}

func TestSelectLocalStylesheet(t *testing.T) {
	s := New("")
	s.RootPath = t.TempDir()
	if err := os.Mkdir(filepath.Join(s.RootPath, "themes"), 0o750); err != nil {
		t.Fatal(err)
	}
	for name, css := range map[string]string{
		"theme.css":         "main { color: green; }",
		"themes/forest.css": "main { color: teal; }",
	} {
		if err := os.WriteFile(filepath.Join(s.RootPath, name), []byte(css), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	s.Stylesheet = "themes/forest.css"
	handler, site, err := s.routes()
	if err != nil {
		t.Fatal(err)
	}
	request := func(path string, status int, content string) {
		t.Helper()
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != status || !strings.Contains(w.Body.String(), content) {
			t.Fatalf("GET %s: got %d %q, want %d containing %q", path, w.Code, w.Body.String(), status, content)
		}
	}
	request(localThemeURL, 200, "teal")
	request("/themes/forest.css", 404, "")
	if err := os.WriteFile(filepath.Join(s.RootPath, "themes", "forest.css"), []byte("main { color: purple; }"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := site.reload(); err != nil {
		t.Fatal(err)
	}
	request(localThemeURL, 200, "purple")

	for _, invalid := range []string{
		"../outside.css", "themes/../../outside.css", "/outside.css",
		"https://example.org/theme.css", "themes/forest.txt", "missing.css", "themes",
	} {
		t.Run(invalid, func(t *testing.T) {
			s.Stylesheet = invalid
			if _, err := s.Routes(); err == nil {
				t.Fatalf("accepted stylesheet %q", invalid)
			}
		})
	}
	t.Run("symlinked parent", func(t *testing.T) {
		if err := os.Symlink(filepath.Join(s.RootPath, "themes"), filepath.Join(s.RootPath, "alias")); err != nil {
			t.Skipf("cannot create symlink: %v", err)
		}
		s.Stylesheet = "alias/forest.css"
		if _, err := s.Routes(); err == nil {
			t.Fatal("accepted a symlinked parent directory")
		}
	})
}
