package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"

	"git.towk2.me/towk/speedybp/internal/blog"
	"github.com/go-chi/chi"
	"github.com/rs/zerolog/log"
)

func (s *Server) getBlog(w http.ResponseWriter, r *http.Request) {
	b := s.loadBlog(w, r)
	if b != nil {
		writeJSON(w, http.StatusOK, b)
	}
}

func (s *Server) listBlogs(w http.ResponseWriter, r *http.Request) {
	entries, err := os.ReadDir(s.PathForBlogs())
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		storageError(w, err)
		return
	}
	blogs := []*blog.Blog{}
	for _, entry := range entries {
		if !entry.IsDir() || blog.ValidateID(entry.Name()) != nil {
			continue
		}
		b, err := blog.Load(s.PathForBlogWithID(entry.Name()))
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			storageError(w, err)
			return
		}
		blogs = append(blogs, b)
	}
	writeJSON(w, http.StatusOK, blogs)
}

func (s *Server) createBlog(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "blog_id")
	if !checkID(w, id) {
		return
	}
	b := blog.NewBlog(id, s.PathForBlogWithID(id))
	b.Name = id
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBytes)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	metadata := struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}{Name: id}
	if err := decoder.Decode(&metadata); err != nil && !errors.Is(err, io.EOF) {
		badBody(w, err)
		return
	} else if err == nil {
		if err := decoder.Decode(new(any)); !errors.Is(err, io.EOF) {
			if err == nil {
				err = fmt.Errorf("expected a single JSON object")
			}
			badBody(w, err)
			return
		}
	}
	b.Name, b.Description = metadata.Name, metadata.Description
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	if err := b.Init(); errors.Is(err, blog.ErrExists) {
		http.Error(w, "blog already exists", http.StatusConflict)
	} else if err != nil {
		storageError(w, err)
	} else {
		w.Header().Set("Location", "/blogs/"+id)
		writeJSON(w, http.StatusCreated, b)
	}
}

func (s *Server) deleteBlog(w http.ResponseWriter, r *http.Request) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	b := s.loadBlog(w, r)
	if b == nil {
		return
	}
	if err := os.RemoveAll(b.RootPath); err != nil {
		storageError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) getBlogPost(w http.ResponseWriter, r *http.Request) {
	p := s.loadPost(w, r)
	if p == nil {
		return
	}
	writeHTML(w, r, []byte(p.HTML))
}

const htmlContentPolicy = "default-src 'none'; img-src 'self' https:; base-uri 'none'"

func writeHTML(w http.ResponseWriter, r *http.Request, html []byte) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if w.Header().Get("Content-Security-Policy") == "" {
		w.Header().Set("Content-Security-Policy", htmlContentPolicy)
	}
	if r.Method == http.MethodHead {
		w.WriteHeader(http.StatusOK)
		return
	}
	w.Write(html)
}

func (s *Server) getPostMetadata(w http.ResponseWriter, r *http.Request) {
	p := s.loadPost(w, r)
	if p != nil {
		p.HTML, p.Contents = "", nil
		writeJSON(w, http.StatusOK, p)
	}
}

func (s *Server) createBlogPost(w http.ResponseWriter, r *http.Request) {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "text/markdown" {
		http.Error(w, "expected text/markdown", http.StatusUnsupportedMediaType)
		return
	}
	if limit := s.maxPostBytes(); limit > 0 {
		r.Body = http.MaxBytesReader(w, r.Body, limit)
	}
	document, err := io.ReadAll(r.Body)
	if err != nil {
		badBody(w, err)
		return
	}
	p, err := blog.RenderPost(document)
	if err != nil {
		badBody(w, err)
		return
	}
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	b := s.loadBlog(w, r)
	if b == nil {
		return
	}
	status := http.StatusCreated
	if _, err := b.LoadPost(p.ID); err == nil {
		status = http.StatusOK
	} else if !errors.Is(err, os.ErrNotExist) {
		storageError(w, err)
		return
	}
	if err := b.SavePost(p); err != nil {
		storageError(w, err)
		return
	}
	w.Header().Set("Location", "/blogs/"+b.ID+"/posts/"+p.ID)
	p.HTML = ""
	writeJSON(w, status, p)
}

func (s *Server) deleteBlogPost(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "post_id")
	if !checkID(w, id) {
		return
	}
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	b := s.loadBlog(w, r)
	if b == nil {
		return
	}
	if err := os.Remove(b.PathForPostWithID(id)); err != nil {
		storageError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) loadBlog(w http.ResponseWriter, r *http.Request) *blog.Blog {
	id := chi.URLParam(r, "blog_id")
	if !checkID(w, id) {
		return nil
	}
	b, err := blog.Load(s.PathForBlogWithID(id))
	if err != nil {
		storageError(w, err)
		return nil
	}
	if b.ID != id {
		storageError(w, fmt.Errorf("blog ID does not match directory"))
		return nil
	}
	return b
}

func (s *Server) loadPost(w http.ResponseWriter, r *http.Request) *blog.Post {
	id := chi.URLParam(r, "post_id")
	if !checkID(w, id) {
		return nil
	}
	b := s.loadBlog(w, r)
	if b == nil {
		return nil
	}
	p, err := b.LoadPost(id)
	if err != nil {
		storageError(w, err)
		return nil
	}
	return p
}

func checkID(w http.ResponseWriter, id string) bool {
	if err := blog.ValidateID(id); err != nil {
		badBody(w, err)
		return false
	}
	return true
}

func badBody(w http.ResponseWriter, err error) {
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		http.Error(w, fmt.Sprintf("request body exceeds %d MiB", tooLarge.Limit/mib), http.StatusRequestEntityTooLarge)
		return
	}
	http.Error(w, err.Error(), http.StatusBadRequest)
}

func storageError(w http.ResponseWriter, err error) {
	if errors.Is(err, os.ErrNotExist) {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	log.Error().Err(err).Msg("storage operation failed")
	http.Error(w, "storage operation failed", http.StatusInternalServerError)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Error().Err(err).Msg("failed to write response")
	}
}
