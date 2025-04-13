package server

import (
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/davidallendj/speedybp/internal/config"
	"github.com/davidallendj/speedybp/internal/markdown"
	"github.com/go-chi/chi"
	"github.com/go-chi/chi/middleware"
	"github.com/goccy/go-json"
)

type Server struct {
	*http.Server
	config *config.Global
}

func New(conf *config.Global) *Server {
	// create default config if none supplied
	if conf == nil {
		c := config.New()
		conf = &c
	}
	newServer := &Server{
		config: conf,
		Server: &http.Server{Addr: conf.Server.Host},
	}
	return newServer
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
	blogRouter.Get("/{blog_id}", GetBlog(s.config))
	blogRouter.Post("/{blog_id}", CreateBlog(s.config))
	blogRouter.Get("/{blog_id}/posts", GetBlogPosts(s.config))
	blogRouter.Get("/{blog_id}/posts/{post_id}", GetBlogPost(s.config))
	blogRouter.Post("/{blog_id}/posts/{post_id}", CreateBlogPost(s.config))

	adminRouter := chi.NewRouter()
	adminRouter.Get("/blog/load", LoadBlog(s.config))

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

	var html = markdown.ToHTML(doc.Contents)
	w.Write(html)
}
