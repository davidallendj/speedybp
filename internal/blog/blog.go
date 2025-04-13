package blog

import (
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/araddon/dateparse"
	"github.com/davidallendj/speedybp/internal/markdown"
	"github.com/davidallendj/speedybp/internal/util/pathx"
	"github.com/goccy/go-json"
)

const (
	META_PATH     = "/.speedybp"
	MANIFEST_PATH = "/meta.json"
)

type metadata map[string]any
type Blog struct {
	Id          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"Description"`
	Version     string    `json:"version"`
	CreatedAt   time.Time `json:"created_at"`
	LastUpdated time.Time `json:"last_updated"`
	RootPath    string    `json:"root_path"`
	Metadata    metadata  `json:"metadata"`
	Owner       string    `json:"owner"`
	posts       []post    `json:"-"`
}

// NewBlog creates a new Blog with default values but does not initialize (i.e. create blog collection at path).
func NewBlog(id string, rootPath string) Blog {
	return Blog{
		Id:          id,
		CreatedAt:   time.Now(),
		LastUpdated: time.Now(),
		RootPath:    rootPath,
		Metadata:    nil,
		posts:       []post{},
	}
}

// Init initializes the Blog instance by creating the directory and default files for the blog collection. This function should only be used once and can be used after adding posts to the object. Otherwise, use the Save() function to save the Blog object at the specified path.
func (b *Blog) Init() error {

	// helper function to create files for initialization in an empty directory
	var make = func() error {
		var manifestPath = b.RootPath + META_PATH + MANIFEST_PATH
		f, err := os.Create(manifestPath)
		if err != nil {

		}

		// make slice of post IDs to store in blog manifest
		bytes, err := json.Marshal(b)
	}

	// check if a file or directory already exists
	if fi, exists := pathx.Exists(b.RootPath); exists {
		// determine if a file or directory
		if fi.IsDir() {
			// directory MUST be empty or else return error
			empty, err := pathx.IsDirEmpty(b.RootPath)
			if err != nil {
				return fmt.Errorf("failed to determine if root path is empty: %v", err)
			}

			if empty {
				err = make()
				if err != nil {

				}
			} else {
				return ErrRootPathDirNotEmpty
			}

		} else {
			// root path MUST NOT be a file
			return ErrRootPathFileExists
		}

	} else {
		// does not exist so create directory and contents
		err := os.MkdirAll(b.RootPath, os.ModeDir)
		if err != nil {

		}
		make()
	}

}

// LoadPosts walks the set root directory and stores post data for *.md and *.mdx files found
func (b *Blog) LoadPosts() {
	err := filepath.WalkDir(b.RootPath, func(path string, d fs.DirEntry, err error) error {
		// handle errors before proceeding
		if err != nil {
			return err
		}

		// ignore directories and continue
		if !d.IsDir() {
			return nil
		}

		// TODO: load the post contents
		contents, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("failed to read path '%s': %v", path, err)
		}

		// parse out the frontmatter from contents
		b.AddPost(filepath.Base(path), contents)
		return nil
	})

	if err != nil {
		log.Println(err)
	}
}

func (b *Blog) AddPost(id string, contents []byte) (*post, error) {
	var (
		p      = NewPost()
		header frontmatter
		err    error
	)
	header, contents, err = markdown.ParseHeader(contents)
	if err != nil {
		return nil, fmt.Errorf("failed to parse blog post header")
	}
	// TODO: check errors for dateparse.ParseAny below
	p.Id = id
	p.Title = header["title"].(string)
	p.Description = header["description"].(string)
	p.Tags = append(p.Tags, header["tags"].([]string)...)
	p.Authors = append(p.Authors, header["authors"].([]string)...)
	p.CreatedAt, err = dateparse.ParseAny(header["created_at"].(string))
	p.LastUpdated, err = dateparse.ParseAny(header["last_updated"].(string))
	p.Footer = append(p.Footer, header["footer"].([]string)...)

	p.Contents = contents
	b.posts = append(b.posts, p)
	return &p, nil
}

func (b *Blog) GetPostByIndex(index int) (*post, error) {
	// check if index is in range
	if index < 0 || index > len(b.posts) {
		return nil, fmt.Errorf("index is out of range")
	}
	return &b.posts[index], nil
}

func (b *Blog) GetPostByID(id string) (*post, error) {
	// find post with matching ID
	for _, post := range b.posts {
		if post.Id == id {
			return &post, nil
		}
	}
	return nil, fmt.Errorf("no match for post %s", id)
}

func (b *Blog) SearchPost() ([]post, error) {
	return nil, nil
}

func (b *Blog) Paginate(pageIndex int, pageCount int) []post {
	var (
		totalPages = len(b.posts)
		pages      []post
	)

	// get all pages if pageCount is negative value
	if pageCount < 0 {
		pageCount = totalPages
	}

	// get posts only within page range
	for i := range pageCount {
		pages = append(pages, b.posts[pageIndex+i])
	}

	return pages
}

func Load(path string) *Blog {

	return &Blog{}
}

// Save the blog collection at root path if initialized.
func (b *Blog) Save(path string) error {
	if !b.IsInitialized() {
		return ErrNotInitialized
	}
	return nil
}

func (b *Blog) IsInitialized() bool {

}

func (b *Blog) GetPostIDs() []string {
	var postIds []string
	for _, post := range b.posts {
		postIds = append(postIds, post.Id)
	}
	return postIds
}
