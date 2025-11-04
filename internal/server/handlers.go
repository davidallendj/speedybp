package server

import (
	"fmt"
	"net/http"
	"os"

	"git.towk2.me/towk/speedybp/internal/blog"
	"github.com/go-chi/chi"
	"github.com/goccy/go-json"
)

func (s *Server) GetBlog() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Load blog metadata by ID and return in response
		var (
			err        error
			contents   []byte
			blogID     = chi.URLParam(r, "id")
			loadedBlog = s.LoadBlogByID(blogID)
		)
		contents, err = json.Marshal(loadedBlog)
		if err != nil {
			http.Error(
				w,
				fmt.Sprintf("failed to marshal blog metadata: %v", err),
				http.StatusInternalServerError,
			)
			return
		}
		w.Write(contents)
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
