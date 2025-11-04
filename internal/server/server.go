package server

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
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
	RootPath string `json:"root"` // root path to Server data
}

func New(host string) *Server {
	if host == "" {
		host = "http://localhost:5051"
	}
	return &Server{
		Server:   &http.Server{Addr: host},
		RootPath: ".",
	}
}

// Init() sets up the default files and directories for the Server
func (s *Server) Init() error {
	// create the default directories
	var err error
	err = os.MkdirAll(s.RootPath, 0o777)
	if err != nil {
		return fmt.Errorf("failed to make Server root path: %v", err)
	}
	err = os.MkdirAll(filepath.Dir(s.PathForExampleBlog()), 0o777)
	if err != nil {
		return fmt.Errorf("failed to make Server plugin path: %v", err)
	}
	err = os.MkdirAll(s.PathForProfiles(), 0o777)
	if err != nil {
		return fmt.Errorf("failed to make Server profile path: %v", err)
	}

	// create the default files
	err = os.WriteFile(s.PathForMetadata(), []byte(FILE_METADATA), 0o777)
	if err != nil {
		return fmt.Errorf("failed to make Server metadata file: %v", err)
	}

	return nil
}

func (s *Server) Serve() error {
	// create new go-chi router with its routes
	router := chi.NewRouter()
	router.Use(middleware.RequestID)
	router.Use(middleware.RealIP)
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)
	router.Use(middleware.StripSlashes)
	router.Use(middleware.Timeout(60 * time.Second))

	// public routes without auth
	blogRouter := chi.NewRouter()
	blogRouter.Get("/{blog_id}", s.GetBlog())
	blogRouter.Post("/{blog_id}", s.CreateBlog())
	blogRouter.Delete("/{blog_id}", s.DeleteBlog())
	blogRouter.Get("/{blog_id}/posts/{post_id}", s.GetBlogPost())
	blogRouter.Post("/{blog_id}/posts", s.CreateBlogPost())
	blogRouter.Delete("/{blog_id}/posts/{post_id}", s.DeleteBlogPost())

	adminRouter := chi.NewRouter()
	// adminRouter.Get("/blog/load", LoadBlog(s.config))

	markdownRouter := chi.NewRouter()
	markdownRouter.Post("/render", RenderHTML)

	router.Mount("/admin", adminRouter)
	router.Mount("/blog", blogRouter)
	router.Mount("/markdown", markdownRouter)

	// always available public routes go here (none at the moment)
	router.HandleFunc("/status", GetStatus())

	s.Handler = router
	return s.ListenAndServe()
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

	body, err = io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to read request body: %v", err), http.StatusInternalServerError)
		return
	}

	err = json.Unmarshal(body, &doc)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to unmarshal request body: %v", err), http.StatusInternalServerError)
		return
	}

	var html = markdown.ToHTML(doc.Contents, true)
	w.Write(html)
}

func (s *Server) LoadBlogByID(id string) *blog.Blog {
	newBlog := blog.NewBlog(id, s.RootPath)
	return &newBlog
}

func SaveBlogToFile(path string, profile *blog.Blog) error {
	return saveToJSONFile(path, profile)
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
	return s.RootPath + RELPATH_BLOGS + "/"
}

func (s *Server) PathForBlogWithID(id string) string {
	return s.RootPath + RELPATH_BLOGS + "/" + id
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
