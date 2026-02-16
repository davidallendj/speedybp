package blog

import (
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"time"

	"git.towk2.me/towk/speedybp/internal/markdown"
	"git.towk2.me/towk/speedybp/internal/util/pathx"
	"github.com/araddon/dateparse"
	"github.com/goccy/go-json"
)

// NewBlog creates a new Blog with default values but does not initialize (i.e.
// create blog collection at path).
func NewBlog(id string, rootPath string) Blog {
	return Blog{
		ID:          id,
		CreatedAt:   time.Now(),
		LastUpdated: time.Now(),
		RootPath:    filepath.Clean(rootPath),
		Metadata:    Metadata{},
		posts:       map[string]Post{},
	}
}

// Init initializes the Blog instance by creating the directory and default
// files for the blog collection. This function should only be used once and can
// be used after adding posts to the object. Otherwise, use the Save() function
// to save the Blog object at the specified path.
func (b *Blog) Init() error {

	// helper function to create files for initialization in an empty directory
	var make = func() error {
		var manifestPath = b.getManifestPath()
		file, err := os.Create(manifestPath)
		if err != nil {
			return fmt.Errorf("failed to create manifest file @%s", manifestPath)
		}

		// make slice of post IDs to store in blog manifest
		content, err := json.Marshal(b)
		if err != nil {
			return fmt.Errorf("failed to marshal manifest contents @%s", manifestPath)
		}

		// write the blog contents to manifest
		_, err = file.Write(content)
		if err != nil {
			return fmt.Errorf("failed to write manifest contents @%s", manifestPath)
		}
		return nil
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

			// directory is empty, so create manifest files
			if empty {
				err = make()
				if err != nil {
					return fmt.Errorf("failed to make default files: %v", err)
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
			return fmt.Errorf("failed to create metadata directory: %v", err)
		}
		err = make()
		if err != nil {
			return fmt.Errorf("failed to make default files: %v", err)
		}
	}
	return nil
}

// LoadPost loads a single post and returns a *Post object relative to
// basePath + blog.RootPath+id
func (b *Blog) LoadPost(id string) (*Post, error) {
	var (
		path     = fmt.Sprintf("%s/%s", b.RootPath, id)
		post     *Post
		contents []byte
		err      error
	)
	// TODO: load the post contents
	contents, err = os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read file '%s': %v", path, err)
	}

	// parse out the frontmatter from contents
	err = json.Unmarshal(contents, &post)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal post contents: %v", err)
	}

	return post, nil
}

// LoadPosts walks the set root directory and stores post data for *.md and
// *.mdx files found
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
		b.AddPostWithContents(filepath.Base(path), contents)
		return nil
	})

	if err != nil {
		log.Println(err)
	}
}

// AddPost() adds a new post to an existing Blog, but only in memory. This function
// does NOT write the post to disk. For persistence, use SavePost() to write an
// individual post or Save() to write the entire blog to disk.
func (b *Blog) AddPost(post *Post) error {
	if post == nil {
		return fmt.Errorf("invalid post (post == nil)")
	}
	b.posts[post.ID] = *post
	return nil
}

// AddPost adds a new post to an existing Blog in memory. List AddPost(), it does
// NOT  write the post to disk. For persistence, use SavePost() to write an
// individual post or Save() to write the entire blog to disk.
func (b *Blog) AddPostWithContents(id string, contents []byte) (*Post, error) {
	var (
		p      = NewPost(id, nil)
		header frontmatter
		err    error
	)
	header, contents, err = markdown.ParseHeader(contents)
	if err != nil {
		return nil, fmt.Errorf("failed to parse blog post header")
	}
	// TODO: check errors for dateparse.ParseAny below
	p.ID = id
	p.Title = header["title"].(string)
	p.Description = header["description"].(string)
	p.Tags = append(p.Tags, header["tags"].([]string)...)
	p.Authors = append(p.Authors, header["authors"].([]string)...)
	p.CreatedAt, err = dateparse.ParseAny(header["created_at"].(string))
	p.LastUpdated, err = dateparse.ParseAny(header["last_updated"].(string))
	p.Footer = append(p.Footer, header["footer"].([]string)...)

	p.Contents = contents
	b.posts[p.ID] = p
	return &p, nil
}

func (b *Blog) AddPosts(posts ...Post) {
	for _, post := range posts {
		b.posts[post.ID] = post
	}
}

// b.SavePost() writes the contents of an individual post to disk. This does NOT,
// however, save the post contents in memory. To load the contents of the post
// into memory, use AddPost() to add a completely new post, b.LoadPost() to read
// the contents of a single post from disk, or b.Load() to load all of the
// contents of a blog.
func (b *Blog) SavePost(post *Post) {

}

func (b *Blog) GetPostByID(id string) (*Post, error) {
	// find post with matching ID
	for _, post := range b.posts {
		if post.ID == id {
			return &post, nil
		}
	}
	return nil, fmt.Errorf("no match for post %s", id)
}

func (b *Blog) SearchPost() ([]Post, error) {
	return nil, nil
}

// Load() loads the properties for a blog as well as the metadata needed to load
// blog posts but not the contents of the blog posts themselves.
func Load(path string) (*Blog, error) {

	return &Blog{}, nil
}

func (b *Blog) Load(path string) error {
	var (
		blog     *Blog
		contents []byte
		err      error
	)
	contents, err = os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("failed to load blog contents: %v", err)
	}

	err = json.Unmarshal(contents, &blog)
	if err != nil {
		return fmt.Errorf("failed to unmarshal blog contents: %v", err)
	}

	return nil
}

func (b *Blog) LoadAtRootPath() error {
	return b.Load(b.RootPath)
}

// Save the blog object relative to the root path if initialized. This does NOT save
// all of the blog posts.
func (b *Blog) Save(path string) error {
	if !b.IsInitialized() {
		return ErrNotInitialized
	}

	contents, err := json.Marshal(b)
	if err != nil {
		return fmt.Errorf("failed to marshal blog: %v", err)
	}

	// write the contents of the blog to a file
	err = os.WriteFile(path, contents, 0o644)
	if err != nil {
		return fmt.Errorf("failed to write blog to '%s': %v", path, err)
	}

	return nil
}

// Save the blog collection at the root path if initialized.
func (b *Blog) SaveAtRootPath() error {
	return b.Save(b.RootPath)
}

// IsInitialized checks that the default directory and metadata
// files are already created and not empty.
func (b *Blog) IsInitialized() bool {
	// check if default directory exists
	if fi, exists := pathx.Exists(b.RootPath); exists {
		// check if path is actually directory
		if !fi.IsDir() {
			return false
		}

		// check if default manifest file exists
		if fi, exists = pathx.Exists(b.getManifestPath()); exists {
			return fi.Size() > 0
		} else if !exists {
			return false
		}
	} else if !exists {
		return false
	}
	return false
}

func (b *Blog) GetPostIDs() []string {
	var postIds []string
	for _, post := range b.posts {
		postIds = append(postIds, post.ID)
	}
	return postIds
}

func (b *Blog) PathForMetadata() string {
	return b.RootPath + RELPATH_METADATA
}

func (b *Blog) getManifestPath() string {
	return b.PathForMetadata() + RELPATH_MANIFEST
}

func (b *Blog) PathForPosts() string {
	return b.RootPath + "/posts/"
}

func (b *Blog) PathForPostWithID(id string) string {
	return b.PathForPosts() + id
}
