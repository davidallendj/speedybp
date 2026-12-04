package server

import (
	"bytes"
	"fmt"
	"html"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"git.towk2.me/towk/speedybp/internal/markdown"
)

const (
	localThemeURL = "/_speedybp/theme.css"
	syntaxCSSURL  = "/_speedybp/syntax.css"
)

// The generated stylesheet is immutable and independent of the selected theme.
var syntaxCSS = func() []byte {
	var buf bytes.Buffer
	markdown.WriteSyntaxCSS(&buf) // bytes.Buffer writes cannot fail.
	return buf.Bytes()
}()

type localTheme struct {
	info fs.FileInfo
	css  []byte
}

func cleanStylesheetPath(name string) (string, error) {
	if strings.ContainsAny(name, `:\`) || !filepath.IsLocal(name) || !strings.EqualFold(filepath.Ext(name), ".css") {
		return "", fmt.Errorf("stylesheet must be a .css file path relative to the blog root")
	}
	return filepath.Clean(filepath.FromSlash(name)), nil
}

func loadLocalTheme(root, stylesheet string, previous localTheme) (localTheme, error) {
	file := root
	parts := strings.Split(stylesheet, string(filepath.Separator))
	for _, dir := range parts[:len(parts)-1] {
		file = filepath.Join(file, dir)
		info, err := os.Lstat(file)
		if err != nil {
			return localTheme{}, err
		}
		if !info.IsDir() {
			return localTheme{}, fmt.Errorf("parent %q must be a directory, not a symlink", dir)
		}
	}
	file = filepath.Join(file, parts[len(parts)-1])
	info, err := os.Lstat(file)
	if err != nil {
		return localTheme{}, err
	}
	if !info.Mode().IsRegular() {
		return localTheme{}, fmt.Errorf("must be a regular file, not a symlink")
	}
	if previous.info != nil && sameRevision(previous.info, info) {
		return previous, nil
	}
	css, err := readLocalFile(file, info, maxStylesheetBytes)
	if err != nil {
		return localTheme{}, err
	}
	return localTheme{info: info, css: css}, nil
}

// themedDocument wraps a fragment already sanitized by the Markdown renderer.
func themedDocument(title string, fragment []byte) []byte {
	if strings.TrimSpace(title) == "" {
		title = "SpeedyBP"
	}
	return []byte(`<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>` + html.EscapeString(title) + `</title>
<link rel="stylesheet" href="` + syntaxCSSURL + `">
<link rel="stylesheet" href="` + localThemeURL + `">
</head>
<body>
<header class="site-header"><a href="/">Home</a></header>
<main>
` + string(fragment) + `
</main>
</body>
</html>
`)
}

func writeCSS(w http.ResponseWriter, r *http.Request, css []byte) {
	w.Header().Set("Content-Type", "text/css; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if r.Method == http.MethodHead {
		w.WriteHeader(http.StatusOK)
		return
	}
	w.Write(css)
}
