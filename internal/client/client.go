package client

import "git.towk2.me/towk/speedybp/internal/blog"

type SpeedyClient struct {
}

func New() SpeedyClient {
	return SpeedyClient{}
}

func (c *SpeedyClient) UploadBlog(newBlog *blog.Blog) error {
	return nil
}
