package server

import (
	"fmt"
	"net/http"

	"github.com/davidallendj/speedybp/internal/blog"
	"github.com/davidallendj/speedybp/internal/config"
	"github.com/go-chi/chi"
	"github.com/goccy/go-json"
)

func LoadBlog(conf *config.Global) http.HandlerFunc {

}

func GetBlog(conf *config.Global) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Load blog metadata by ID and return in response
		var (
			err        error
			b          []byte
			loadedBlog = blog.Load(conf.RootPath)
		)
		b, err = json.Marshal(loadedBlog)
		if err != nil {
			http.Error(w, fmt.Sprintf("failed to marshal blog metadata: %v", err), http.StatusInternalServerError)
			return
		}
		w.Write(b)
	}
}

// CreateBlog
func CreateBlog(conf *config.Global) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var (
			id      = chi.URLParam(r, "id")
			newBlog = blog.NewBlog(id, conf.RootPath)
			err     error
		)

		// Create a new blog on disk if it does not exist
		err = newBlog.Save(conf.RootPath)
		if err != nil {
			http.Error(w, blog.ErrExists.Error(), http.StatusInternalServerError)
		}
	}
}

func GetBlogPosts(conf *config.Global) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

	}
}

func GetBlogPost(conf *config.Global) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var (
			id         = chi.URLParam(r, "id")
			loadedBlog = blog.Load(conf.RootPath)
		)

		// load the blog then look up post
		loadedBlog.LoadPosts()
	}
}

func CreateBlogPost(conf *config.Global) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var (
			post = blog.NewPost()
			err  error
		)
		// decode input JSON into post
		err = json.NewDecoder(r.Body).Decode(&post)
		if err != nil {
			http.Error(w, fmt.Sprintf("failed to decode input"), http.StatusBadRequest)
			return
		}

		// store the post in a blog

	}
}

func GetStatus() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

	}
}
