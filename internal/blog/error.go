package blog

import "errors"

var (
	ErrExists              = errors.New("blog exists")
	ErrNotExists           = errors.New("blog does not exists")
	ErrNotInitialized      = errors.New("blog is not initialized")
	ErrRootPathFileExists  = errors.New("file exists at root path")
	ErrRootPathDirNotEmpty = errors.New("directory not empty at root path")
)
