package cache

import "github.com/davidallendj/speedybp/internal/blog"

type BlogStorage Storage[blog.Blog]

func (bs *BlogStorage) Create(object *blog.Blog) (*blog.Blog, error) {

}

func (bs *BlogStorage) List() []*blog.Blog {

}

func (bs *BlogStorage) Get(id string) (*blog.Blog, error)
