package blog

type Manager struct {
	blogs []Blog
}

func (m *Manager) LoadBlogs(paths []string) {
	for _, path := range paths {
		b := NewBlog(path, path)
		b.LoadPosts()
	}
}
