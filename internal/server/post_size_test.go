package server

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPostSizeLimit(t *testing.T) {
	t.Setenv("SPEEDYBP_PUBLISH_TOKEN", "test-token")
	s := New("")
	s.RootPath = t.TempDir()
	const prefix = "---\nid: hello\ntitle: Hello\n---\n# Hello\n\n<!--\n"
	const suffix = "\n-->\n"
	document := func(size int) string {
		return prefix + strings.Repeat("x", size-len(prefix)-len(suffix)) + suffix
	}
	exact := document(defaultMaxPostBytes)
	tooLarge := document(defaultMaxPostBytes + 1)
	file := filepath.Join(s.RootPath, "hello.md")
	write := func(body string) {
		t.Helper()
		if err := os.WriteFile(file, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	request := func(handler http.Handler, method, path, media, body string, status int) {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", media)
		req.Header.Set("Authorization", "Bearer test-token")
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		if res.Code != status {
			t.Fatalf("%s %s: got %d, want %d (%s)", method, path, res.Code, status, res.Body.String())
		}
	}
	write(exact)
	handler, site, err := s.routes()
	if err != nil {
		t.Fatal(err)
	}
	request(handler, "GET", "/hello", "", "", 200)
	request(handler, "POST", "/blogs/test", "application/json", "{}", 201)
	request(handler, "POST", "/blogs/test/posts", "text/markdown", exact, 201)
	write(tooLarge)
	if err := site.reload(); err == nil || !strings.Contains(err.Error(), "10 MiB") {
		t.Fatalf("oversized hot reload: %v", err)
	}
	request(handler, "GET", "/hello", "", "", 200)

	s.NoPostSizeLimit = true
	handler, err = s.Routes()
	if err != nil {
		t.Fatal(err)
	}
	request(handler, "GET", "/hello", "", "", 200)
	request(handler, "POST", "/blogs/test/posts", "text/markdown", tooLarge, 200)
	oversizedJSON := strings.Repeat(" ", mib+1) + "{}"
	request(handler, "POST", "/blogs/other", "application/json", oversizedJSON, 413)
	request(handler, "POST", "/markdown/render", "application/json", oversizedJSON, 413)
	if err := os.WriteFile(filepath.Join(s.RootPath, "theme.css"), []byte(strings.Repeat(" ", mib+1)), 0o600); err != nil {
		t.Fatal(err)
	}
	s.Stylesheet = "theme.css"
	if _, err := s.Routes(); err == nil || !strings.Contains(err.Error(), "1 MiB") {
		t.Fatalf("oversized stylesheet without post limit: %v", err)
	}
}
