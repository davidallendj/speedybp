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

const maxLocalMarkdownBytes = 1 << 20 // 1 MiB per source file
const localReloadInterval = time.Second

type localPage struct {
	route  string
	source string
	info   fs.FileInfo
	html   []byte
}

type localPages map[string]localPage

// localSite serves an immutable snapshot while a single background worker builds
// the next one. Request paths are never used to open files on disk.
type localSite struct {
	root    string
	current atomic.Pointer[localPages]
}

func newLocalSite(root string) (*localSite, error) {
	root, err := filepath.EvalSymlinks(root)
	if err != nil {
		return nil, err
	}
	pages, _, err := loadLocalPages(root, nil)
	if err != nil {
		return nil, err
	}
	site := &localSite{root: root}
	site.current.Store(&pages)
	log.Info().Int("pages", len(pages)).Msg("loaded local Markdown pages")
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
					log.Warn().Err(err).Msg("could not reload local Markdown; keeping the previous pages")
					lastError = message
				}
				continue
			}
			lastError = ""
		}
	}
}

func (site *localSite) reload() error {
	pages, changed, err := loadLocalPages(site.root, *site.current.Load())
	if err == nil && changed {
		site.current.Store(&pages)
		log.Info().Int("pages", len(pages)).Msg("reloaded local Markdown pages")
	}
	return err
}

func loadLocalPages(root string, previous localPages) (localPages, bool, error) {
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
		body, err := readLocalMarkdown(filename, info)
		if err != nil {
			return fmt.Errorf("%s: %w", rel, err)
		}
		_, body, err = markdown.ParseHeader(body)
		if err != nil {
			return fmt.Errorf("%s: %w", rel, err)
		}
		pages[key] = localPage{route: route, source: rel, info: info, html: markdown.ToHTML(body, true)}
		changed = true
		return nil
	})
	return pages, changed || len(pages) != len(previous), err
}

func sameRevision(a, b fs.FileInfo) bool {
	return os.SameFile(a, b) && a.Size() == b.Size() && a.ModTime().Equal(b.ModTime())
}

func readLocalMarkdown(filename string, expected fs.FileInfo) ([]byte, error) {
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
	if actual.Size() > maxLocalMarkdownBytes {
		return nil, fmt.Errorf("Markdown file exceeds 1 MiB")
	}
	body, err := io.ReadAll(io.LimitReader(f, maxLocalMarkdownBytes+1))
	if err != nil {
		return nil, err
	}
	if len(body) > maxLocalMarkdownBytes {
		return nil, fmt.Errorf("Markdown file exceeds 1 MiB")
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
	case "blogs", "markdown", "status":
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
	page, exists := (*site.current.Load())[localRouteKey(r.URL.Path)]
	if !exists {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if r.URL.Path != page.route {
		target := (&url.URL{Path: page.route, RawQuery: r.URL.RawQuery}).String()
		http.Redirect(w, r, target, http.StatusPermanentRedirect)
		return
	}
	writeHTML(w, r, page.html)
}
