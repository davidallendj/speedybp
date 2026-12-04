package blog

import (
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"time"

	"git.towk2.me/towk/speedybp/internal/util/pathx"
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
	if err := ValidateID(b.ID); err != nil {
		return err
	}
	if b.IsInitialized() {
		return ErrExists
	}
	if err := os.MkdirAll(b.PathForMetadata(), 0o750); err != nil {
		return err
	}
	return writeJSON(b.getManifestPath(), b)
}

// LoadPost loads a single post and returns a *Post object relative to
// basePath + blog.RootPath+id
func (b *Blog) LoadPost(id string) (*Post, error) {
	if err := ValidateID(id); err != nil {
		return nil, err
	}
	var (
		path     = b.PathForPostWithID(id)
		post     *Post
		contents []byte
		err      error
	)
	// TODO: load the post contents
	contents, err = os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read post: %w", err)
	}

	err = json.Unmarshal(contents, &post)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal post contents: %v", err)
	}

	if post == nil || post.ID != id {
		return nil, fmt.Errorf("invalid stored post")
	}
	return post, nil
}

// LoadPosts walks the root directory and loads Markdown posts into memory.
func (b *Blog) LoadPosts() {
	err := filepath.WalkDir(b.RootPath, func(path string, d fs.DirEntry, err error) error {
		// handle errors before proceeding
		if err != nil {
			return err
		}

		// ignore directories and continue
		if d.IsDir() || filepath.Ext(path) != ".md" {
			return nil
		}

		// TODO: load the post contents
		contents, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("failed to read path '%s': %v", path, err)
		}

		// parse out the frontmatter from contents
		_, err = b.AddPostWithContents("", contents)
		return err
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
	p, err := RenderPost(contents)
	if err != nil {
		return nil, err
	}
	if id != "" && id != p.ID {
		return nil, fmt.Errorf("post ID does not match frontmatter")
	}
	return p, b.AddPost(p)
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
func (b *Blog) SavePost(post *Post) error {
	if post == nil {
		return fmt.Errorf("post is required")
	}
	if err := ValidateID(post.ID); err != nil {
		return err
	}
	if !b.IsInitialized() {
		return ErrNotInitialized
	}
	if err := os.MkdirAll(b.PathForPosts(), 0o750); err != nil {
		return err
	}
	return writeJSON(b.PathForPostWithID(post.ID), post)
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
	b := NewBlog("", path)
	if err := b.LoadAtRootPath(); err != nil {
		return nil, err
	}
	return &b, nil
}

func (b *Blog) Load(path string) error {
	var (
		blog     *Blog
		contents []byte
		err      error
	)
	contents, err = os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("failed to load blog contents: %w", err)
	}

	err = json.Unmarshal(contents, &blog)
	if err != nil {
		return fmt.Errorf("failed to unmarshal blog contents: %v", err)
	}
	if blog == nil || ValidateID(blog.ID) != nil {
		return fmt.Errorf("invalid blog manifest")
	}
	blog.RootPath = b.RootPath
	blog.posts = make(map[string]Post)
	*b = *blog
	return nil
}

func (b *Blog) LoadAtRootPath() error {
	return b.Load(b.getManifestPath())
}

// Save the blog object relative to the root path if initialized. This does NOT save
// all of the blog posts.
func (b *Blog) Save(path string) error {
	if !b.IsInitialized() {
		return ErrNotInitialized
	}

	return writeJSON(path, b)
}

// Save the blog collection at the root path if initialized.
func (b *Blog) SaveAtRootPath() error {
	return b.Save(b.getManifestPath())
}

// writeJSON replaces an entry atomically so readers never see a partial write.
func writeJSON(path string, value any) error {
	file, err := os.CreateTemp(filepath.Dir(path), ".speedybp-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	if err := json.NewEncoder(file).Encode(value); err != nil {
		file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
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
	return filepath.Join(b.RootPath, RELPATH_MANIFEST)
}

func (b *Blog) PathForPosts() string {
	return filepath.Join(b.RootPath, "posts")
}

func (b *Blog) PathForPostWithID(id string) string {
	return filepath.Join(b.PathForPosts(), id+".json")
}
