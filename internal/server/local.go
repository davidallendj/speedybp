package server

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"git.towk2.me/towk/speedybp/internal/markdown"
	"github.com/rs/zerolog/log"
)

const localReloadInterval = time.Second

type localPage struct {
	route  string
	source string
	info   fs.FileInfo
	html   []byte
}

type localPages map[string]localPage

type localSnapshot struct {
	pages localPages
	theme localTheme
}

// localSite serves an immutable snapshot while a single background worker builds
// the next one. Request paths are never used to open files on disk.
type localSite struct {
	root       string
	stylesheet string
	postLimit  int64
	current    atomic.Pointer[localSnapshot]
}

func newLocalSite(root, stylesheet string, postLimit int64) (*localSite, error) {
	root, err := filepath.EvalSymlinks(root)
	if err != nil {
		return nil, err
	}
	if stylesheet != "" {
		var err error
		stylesheet, err = cleanStylesheetPath(stylesheet)
		if err != nil {
			return nil, err
		}
	}
	site := &localSite{root: root, stylesheet: stylesheet, postLimit: postLimit}
	snapshot, _, err := site.load(localSnapshot{})
	if err != nil {
		return nil, err
	}
	site.current.Store(&snapshot)
	log.Info().Int("pages", len(snapshot.pages)).Msg("loaded local Markdown pages")
	return site, nil
}

func (site *localSite) watch(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	var lastError string
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := site.reload(); err != nil {
				if message := err.Error(); message != lastError {
					log.Warn().Err(err).Msg("could not reload local blog; keeping the previous version")
					lastError = message
				}
				continue
			}
			lastError = ""
		}
	}
}

func (site *localSite) reload() error {
	snapshot, changed, err := site.load(*site.current.Load())
	if err == nil && changed {
		site.current.Store(&snapshot)
		log.Info().Int("pages", len(snapshot.pages)).Msg("reloaded local blog")
	}
	return err
}

func (site *localSite) load(previous localSnapshot) (localSnapshot, bool, error) {
	pages, changed, err := loadLocalPages(site.root, previous.pages, site.stylesheet != "", site.postLimit)
	if err != nil {
		return localSnapshot{}, false, err
	}
	next := localSnapshot{pages: pages}
	if site.stylesheet != "" {
		theme, err := loadLocalTheme(site.root, site.stylesheet, previous.theme)
		if err != nil {
			return localSnapshot{}, false, fmt.Errorf("stylesheet %q: %w", site.stylesheet, err)
		}
		next.theme = theme
		changed = changed || theme.info != previous.theme.info
	}
	return next, changed, nil
}

func loadLocalPages(root string, previous localPages, themed bool, postLimit int64) (localPages, bool, error) {
	pages := make(localPages)
	changed := false
	err := filepath.WalkDir(root, func(filename string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if filename == root {
			if !entry.IsDir() {
				return fmt.Errorf("%q is not a directory", root)
			}
			return nil
		}
		rel, err := filepath.Rel(root, filename)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		first, _, _ := strings.Cut(rel, "/")
		if strings.HasPrefix(entry.Name(), ".") || reservedLocalPath(first) {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		ext := path.Ext(rel)
		if !entry.Type().IsRegular() || !strings.EqualFold(ext, ".md") {
			return nil
		}
		stem := strings.TrimSuffix(rel, ext)
		route := "/" + stem
		if path.Base(stem) == "index" {
			route = strings.TrimSuffix(route, "index")
		}
		if reservedLocalPath(route) {
			return nil
		}
		key := localRouteKey(route)
		if other, exists := pages[key]; exists {
			return fmt.Errorf("%q and %q both map to %s", other.source, rel, key)
		}
		info, err := entry.Info()
		if err != nil {
			return fmt.Errorf("%s: %w", rel, err)
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("%s: not a regular file", rel)
		}
		if old, exists := previous[key]; exists && old.source == rel && sameRevision(old.info, info) {
			pages[key] = old
			return nil
		}
		body, err := readLocalFile(filename, info, postLimit)
		if err != nil {
			return fmt.Errorf("%s: %w", rel, err)
		}
		header, body, err := markdown.ParseHeader(body)
		if err != nil {
			return fmt.Errorf("%s: %w", rel, err)
		}
		html := markdown.ToHTML(body, true)
		if themed {
			title, _ := header["title"].(string)
			html = themedDocument(title, html)
		}
		pages[key] = localPage{route: route, source: rel, info: info, html: html}
		changed = true
		return nil
	})
	return pages, changed || len(pages) != len(previous), err
}

func sameRevision(a, b fs.FileInfo) bool {
	return os.SameFile(a, b) && a.Size() == b.Size() && a.ModTime().Equal(b.ModTime())
}

// A zero limit allows files of any size.
func readLocalFile(filename string, expected fs.FileInfo, limit int64) ([]byte, error) {
	f, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	actual, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !sameRevision(expected, actual) {
		return nil, fmt.Errorf("file changed while being opened")
	}
	var reader io.Reader = f
	if limit > 0 {
		if actual.Size() > limit {
			return nil, fmt.Errorf("file exceeds %d MiB", limit/mib)
		}
		reader = io.LimitReader(f, limit+1)
	}
	body, err := io.ReadAll(reader)
	if err != nil {
		return nil, err
	}
	if limit > 0 && int64(len(body)) > limit {
		return nil, fmt.Errorf("file exceeds %d MiB", limit/mib)
	}
	after, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !sameRevision(actual, after) {
		return nil, fmt.Errorf("file changed while being read")
	}
	return body, nil
}

func reservedLocalPath(route string) bool {
	first, _, _ := strings.Cut(strings.TrimPrefix(route, "/"), "/")
	switch strings.ToLower(first) {
	case "blogs", "markdown", "status", "_speedybp":
		return true
	default:
		return false
	}
}

func localRouteKey(route string) string {
	if route == "/" {
		return route
	}
	return strings.TrimSuffix(route, "/")
}

func (site *localSite) serveHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-cache")
	snapshot := site.current.Load()
	isTheme := site.stylesheet != "" && r.URL.Path == localThemeURL
	page, exists := snapshot.pages[localRouteKey(r.URL.Path)]
	exists = exists || isTheme
	if !exists {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if isTheme {
		writeCSS(w, r, snapshot.theme.css)
		return
	}
	if r.URL.Path != page.route {
		target := (&url.URL{Path: page.route, RawQuery: r.URL.RawQuery}).String()
		http.Redirect(w, r, target, http.StatusPermanentRedirect)
		return
	}
	if site.stylesheet != "" {
		w.Header().Set("Content-Security-Policy", htmlContentPolicy+"; style-src 'self'")
	}
	writeHTML(w, r, page.html)
}
