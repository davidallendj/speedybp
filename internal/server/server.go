package server

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"git.towk2.me/towk/speedybp/internal/blog"
	"git.towk2.me/towk/speedybp/internal/markdown"
	"github.com/go-chi/chi"
	"github.com/go-chi/chi/middleware"
	"github.com/goccy/go-json"
	"github.com/rs/zerolog/log"
)

type Server struct {
	*http.Server
	RootPath        string `json:"root"` // root path to Server data
	StoreOnly       bool
	Stylesheet      string
	NoPostSizeLimit bool
	publishToken    string
	writeMu         sync.Mutex
}

const (
	mib                 = 1 << 20
	defaultMaxPostBytes = 10 * mib
	maxRequestBytes     = mib
	maxStylesheetBytes  = mib
)

func (s *Server) maxPostBytes() int64 {
	if s.NoPostSizeLimit {
		return 0
	}
	return defaultMaxPostBytes
}

func New(host string) *Server {
	if host == "" {
		host = "localhost:5555"
	}
	return &Server{
		Server:       &http.Server{Addr: host, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second},
		RootPath:     ".",
		publishToken: os.Getenv("SPEEDYBP_PUBLISH_TOKEN"),
	}
}

// Init prepares the server data directory.
func (s *Server) Init() error {
	return os.MkdirAll(s.PathForBlogs(), 0o750)
}

func (s *Server) Serve() error {
	handler, site, err := s.routes()
	if err != nil {
		return err
	}
	s.Handler = handler
	if site != nil {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		go site.watch(ctx, localReloadInterval)
	}
	log.Info().Str("addr", s.Addr).Str("root_path", s.RootPath).Msg("starting server")
	return s.ListenAndServe()
}

func (s *Server) Routes() (http.Handler, error) {
	handler, _, err := s.routes()
	return handler, err
}

func (s *Server) routes() (http.Handler, *localSite, error) {
	// create new go-chi router with its routes
	router := chi.NewRouter()
	router.Use(middleware.RequestID)
	router.Use(middleware.RealIP)
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)
	router.Use(middleware.StripSlashes)
	router.Use(middleware.Timeout(60 * time.Second))

	router.Get("/blogs", s.listBlogs)
	router.Get("/blogs/{blog_id}", s.getBlog)
	router.Get("/blogs/{blog_id}/posts/{post_id}", s.getBlogPost)
	router.Get("/blogs/{blog_id}/posts/{post_id}/metadata", s.getPostMetadata)
	router.With(s.requirePublishToken).Group(func(writes chi.Router) {
		writes.Post("/blogs/{blog_id}", s.createBlog)
		writes.Delete("/blogs/{blog_id}", s.deleteBlog)
		writes.Post("/blogs/{blog_id}/posts", s.createBlogPost)
		writes.Delete("/blogs/{blog_id}/posts/{post_id}", s.deleteBlogPost)
	})
	router.Post("/markdown/render", RenderHTML)
	router.Get(syntaxCSSURL, serveSyntaxCSS)
	router.Head(syntaxCSSURL, serveSyntaxCSS)
	router.Get("/status", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	if s.StoreOnly {
		return router, nil, nil
	}
	site, err := newLocalSite(s.RootPath, s.Stylesheet, s.maxPostBytes())
	if err != nil {
		return nil, nil, fmt.Errorf("load local Markdown: %w", err)
	}
	router.NotFound(site.serveHTTP)
	return router, site, nil
}

func serveSyntaxCSS(w http.ResponseWriter, r *http.Request) {
	writeCSS(w, r, syntaxCSS)
}

func (s *Server) requirePublishToken(next http.Handler) http.Handler {
	expected := sha256.Sum256([]byte(s.publishToken))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.publishToken == "" {
			http.Error(w, "publishing is disabled", http.StatusForbidden)
			return
		}
		scheme, token, _ := strings.Cut(r.Header.Get("Authorization"), " ")
		provided := sha256.Sum256([]byte(token))
		if !strings.EqualFold(scheme, "Bearer") || subtle.ConstantTimeCompare(expected[:], provided[:]) != 1 {
			w.Header().Set("WWW-Authenticate", `Bearer realm="speedybp"`)
			http.Error(w, "publish token required", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// ROUTES
func RenderHTML(w http.ResponseWriter, r *http.Request) {
	type (
		RenderOpts struct {
			IncludeTOC      bool   `json:"include_toc"`
			IncludeMetadata bool   `json:"include_meta"`
			Sanitize        bool   `json:"sanitize"`
			Encoding        string `json:"encoding"`
		}
		InputDocument struct {
			Contents []byte     `json:"contents"`
			Options  RenderOpts `json:"options"`
		}
		OutputDocument struct {
			TOC      []byte `json:"toc"`
			Metadata []byte `json:"metadata"`
			Contents []byte `json:"contents"`
		}
	)
	var (
		doc  InputDocument
		body []byte
		err  error
	)

	body, err = io.ReadAll(http.MaxBytesReader(w, r.Body, maxRequestBytes))
	if err != nil {
		badBody(w, err)
		return
	}

	err = json.Unmarshal(body, &doc)
	if err != nil {
		badBody(w, err)
		return
	}

	var html = markdown.ToHTML(doc.Contents, true)
	writeHTML(w, r, html)
}

func (s *Server) LoadBlogByID(id string) *blog.Blog {
	newBlog := blog.NewBlog(id, s.RootPath)
	return &newBlog
}

func SaveBlogToFile(path string, profile *blog.Blog) error {
	return saveToJSONFile(path, profile)
}

// MigrateRoot moves files *from* server root path *to* a new path.
func MigrateRoot(src string, dest string, deleteSource bool) error {

	// src should be directory with valid .speedybp file

	var err = os.CopyFS(dest, os.DirFS(src))
	if err != nil {

	}

	// delete the source
	if deleteSource {
		os.RemoveAll(src)
	}
	return nil
}

func loadFromJSONFile[T any](path string) (*T, error) {
	var (
		res      *T
		contents []byte
		err      error
	)

	contents, err = os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %v", err)
	}

	err = json.Unmarshal(contents, &res)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal contents from JSON: %v", err)
	}

	return res, err
}

func saveToJSONFile[T any](path string, data T) error {
	var (
		contents []byte
		err      error
	)
	contents, err = json.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to marshal data to JSON: %v", err)
	}
	err = os.WriteFile(path, contents, os.ModePerm)
	if err != nil {
		return fmt.Errorf("failed to write JSON to file: %v", err)
	}

	return nil
}

func (s *Server) PathForBlogs() string {
	return filepath.Join(s.RootPath, "blogs")
}

func (s *Server) PathForBlogWithID(id string) string {
	return filepath.Join(s.PathForBlogs(), id)
}

func (s *Server) PathForBlogPostWithID(blogID string, postID string) string {
	return s.PathForBlogWithID(blogID) + "/" + postID
}

func (s *Server) PathForExampleBlog() string {
	return s.RootPath + RELPATH_EXAMPLE_BLOG
}

func (s *Server) PathForProfiles() string {
	return s.RootPath + RELPATH_PROFILES + "/"
}

func (s *Server) PathForMetadata() string {
	return s.RootPath + RELPATH_METADATA
}

func (s *Server) writeErrorResponse(w http.ResponseWriter, message string, code int) {
	http.Error(w, message, code)
	log.Error().Msg(message)
}
