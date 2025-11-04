package cache

import "git.towk2.me/towk/speedybp/internal/blog"

type BlogStorage Storage[blog.Blog]

func (bs *BlogStorage) Create(object *blog.Blog) (*blog.Blog, error) {
	var (
		b = &blog.Blog{}
	)
	return b, nil
}

func (bs *BlogStorage) Get(id string) (*blog.Blog, error) {
	var (
		b = &blog.Blog{}
	)
	return b, nil
}

func (bs *BlogStorage) Update() (*blog.Blog, error) {
	var (
		b = &blog.Blog{}
	)
	return b, nil
}

func (bs *BlogStorage) Delete(id string) {

}
