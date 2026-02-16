package server

import (
	"fmt"
	"net/http"
	"os"

	"git.towk2.me/towk/speedybp/internal/blog"
	"github.com/go-chi/chi"
	"github.com/goccy/go-json"
	"github.com/rs/zerolog/log"
)

// GetBlog loads a blog's metadata by ID and return as JSON response
func (s *Server) GetBlog() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var (
			contents    []byte
			contentType string
			blogID      = chi.URLParam(r, "id")
			loadedBlog  = s.LoadBlogByID(blogID)
			err         error
		)

		// content type header must be application/json
		contentType = r.Header.Get("Content-Type")
		if contentType != "application/json" {
			http.Error(
				w,
				"content type must be 'application/json'",
				http.StatusBadRequest,
			)
			return
		}

		// marshal loaded blog metadata and send as JSON response
		contents, err = json.Marshal(loadedBlog)
		if err != nil {
			http.Error(
				w,
				fmt.Sprintf("failed to marshal blog metadata: %v", err),
				http.StatusInternalServerError,
			)
			return
		}

		_, err = w.Write(contents)
		if err != nil {
			log.Error().Err(err).Msgf("failed to write response: %v", err)
			return
		}
	}
}

func (s *Server) ListBlogs() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var (
			contents []byte
			blogs    []*blog.Blog
			err      error
		)

		// get all entries at the server's root path for blogs
		entries, err := os.ReadDir(s.PathForBlogs())
		if err != nil {
			log.Error().
				Err(err).
				Str("path", s.PathForBlogs()).
				Msg("failed to read directory")
			return
		}

		// check for blog metadata in each sub-directory
		for _, entry := range entries {
			// we're only interested in directories and not files
			if !entry.IsDir() {
				continue
			}

			// read the JSON metadata file for the blog
			contents, err = os.ReadFile(entry.Name() + blog.RELPATH_MANIFEST)
			if err != nil {
				log.Error().
					Err(err).
					Str("path", entry.Name()+blog.RELPATH_MANIFEST).
					Msg("failed to read blog metadata")
				continue
			}

			var newBlog *blog.Blog
			err = json.Unmarshal(contents, &newBlog)
			if err != nil {
				log.Error().
					Err(err).
					Str("path", entry.Name()+blog.RELPATH_MANIFEST).
					Msg("failed to unmarshal blog metadata")
				continue
			}

			blogs = append(blogs, newBlog)
		}

		// send the blog metadata back to the client
		contents, err = json.Marshal(blogs)
		if err != nil {
			log.Error().
				Err(err).
				Msg("failed to marshal response content")
			http.Error(
				w,
				fmt.Sprintf("failed to marshal response content: %v", err),
				http.StatusInternalServerError,
			)
			return
		}

		_, err = w.Write(contents)
		if err != nil {
			log.Error().Err(err).Msgf("failed to write response: %v", err)
			return
		}
	}
}

// CreateBlog
func (s *Server) CreateBlog() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var (
			id       = chi.URLParam(r, "id")
			blogPath = s.PathForBlogWithID(id)
			newBlog  = blog.NewBlog(id, blogPath)
			err      error
		)

		// Create a new blog on disk if it does not exist
		err = newBlog.Save(s.RootPath)
		if err != nil {
			http.Error(
				w,
				blog.ErrExists.Error(),
				http.StatusInternalServerError,
			)
			return
		}
	}
}

func (s *Server) DeleteBlog() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var (
			blogID   = chi.URLParam(r, "blog_id")
			blogPath = s.PathForBlogWithID(blogID)
			err      error
		)

		err = os.RemoveAll(blogPath)
		if err != nil {
			http.Error(
				w,
				fmt.Sprintf("failed to delete blog with ID '%s': %v", blogID, err),
				http.StatusInternalServerError,
			)
			return
		}

	}
}

func (s *Server) GetBlogPost() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var (
			blogID     = chi.URLParam(r, "blog_id")
			postID     = chi.URLParam(r, "post_id")
			loadedBlog *blog.Blog
			loadedPost *blog.Post
			contents   []byte
			err        error
		)

		// load the blog then look up post
		loadedBlog, err = blog.Load(s.PathForBlogWithID(blogID))
		if err != nil {
			http.Error(
				w,
				fmt.Sprintf("failed to load blog with ID '%s': %v", blogID, err),
				http.StatusBadRequest,
			)
			return
		}

		loadedPost, err = loadedBlog.LoadPost(postID)
		if err != nil {
			http.Error(
				w,
				fmt.Sprintf("failed to load blog post with ID '%s': %v", postID, err),
				http.StatusBadRequest,
			)
			return
		}

		contents, err = json.Marshal(loadedPost)
		if err != nil {
			http.Error(
				w,
				fmt.Sprintf("failed to marshal post contents: %v", err),
				http.StatusBadRequest,
			)
			return
		}

		w.WriteHeader(http.StatusOK)
		w.Write(contents)
	}
}

func (s *Server) CreateBlogPost() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var (
			post     = blog.NewPost("", nil)
			blogID   = chi.URLParam(r, "blog_id")
			blogPath = s.PathForBlogWithID(blogID)
			newBlog  *blog.Blog
			err      error
		)

		// decode input JSON into post
		err = json.NewDecoder(r.Body).Decode(&post)
		if err != nil {
			http.Error(
				w,
				fmt.Sprintf("failed to decode input: %v", err),
				http.StatusBadRequest,
			)
			return
		}

		// get blog using blog ID
		newBlog, err = blog.Load(blogPath)
		if err != nil {
			http.Error(
				w,
				fmt.Sprintf("failed to load blog with ID '%s': %v", blogID, err),
				http.StatusInternalServerError,
			)
			return
		}

		// store the post in a blog
		newBlog.SavePost(&post)
		w.WriteHeader(http.StatusOK)
	}
}

func (s *Server) DeleteBlogPost() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var (
			blogID       = chi.URLParam(r, "blog_id")
			postID       = chi.URLParam(r, "post_id")
			blogPostPath string
			err          error
		)

		blogPostPath = s.PathForBlogPostWithID(blogID, postID)
		err = os.RemoveAll(blogPostPath)
		if err != nil {
			http.Error(
				w,
				fmt.Sprintf("failed to remove blog post with ID '%s'", postID),
				http.StatusInternalServerError,
			)
			return
		}

		w.WriteHeader(http.StatusOK)
	}
}

func GetStatus() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(``))
	}
}
