package blog

import "time"

type (
	KVData      map[string]any
	frontmatter KVData
	Metadata    struct {
		HomeIndexURL string `json:"home_index_url"`
		PostCount    int    `json:"post_count"`
		PostsPerPage int    `json:"post_per_page"`
	}
	Blog struct {
		ID          string          `json:"id"`
		Name        string          `json:"name"`
		Description string          `json:"description"`
		Version     string          `json:"version"`
		CreatedAt   time.Time       `json:"created_at"`
		LastUpdated time.Time       `json:"last_updated"`
		RootPath    string          `json:"root_path"`
		Metadata    Metadata        `json:"metadata"`
		Data        KVData          `json:"data"`
		Owner       string          `json:"owner"`
		posts       map[string]Post `json:"-"`
	}

	Post struct {
		ID          string    `json:"id"`
		Title       string    `json:"title"`
		Description string    `json:"description"`
		Tags        []string  `json:"tags"`
		Authors     []string  `json:"authors"`
		Footer      []string  `json:"footer"`
		Contents    []byte    `json:"contents"`
		CreatedAt   time.Time `json:"created_at"`
		LastUpdated time.Time `json:"last_updated"`
	}
)
