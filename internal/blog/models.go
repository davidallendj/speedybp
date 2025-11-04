package blog

import "time"

type (
	Metadata    map[string]any
	frontmatter Metadata
	Blog        struct {
		Id          string          `json:"id"`
		Name        string          `json:"name"`
		Description string          `json:"description"`
		Version     string          `json:"version"`
		CreatedAt   time.Time       `json:"created_at"`
		LastUpdated time.Time       `json:"last_updated"`
		RootPath    string          `json:"root_path"`
		Metadata    Metadata        `json:"metadata"`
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
