package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"git.towk2.me/towk/speedybp/internal/blog"
)

type SpeedyClient struct {
	*http.Client
	Host string `json:"host"`
}

func New(host string) SpeedyClient {
	return SpeedyClient{
		Host:   host,
		Client: &http.Client{},
	}
}

func (c *SpeedyClient) GetBlog(id string) (*blog.Blog, error) {
	var (
		foundBlog *blog.Blog
		req       *http.Request
		resp      *http.Response
		body      []byte
		err       error
	)

	// make request to GET /blog endpoint
	reader := bytes.NewReader(nil)
	req, err = http.NewRequest(http.MethodGet, c.Host+"/blog", reader)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %v", err)
	}

	// execute the request
	resp, err = c.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %v", err)
	}

	// read the response body
	body, err = io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %v", err)
	}

	// take the response and unmarshal into blog object
	err = json.Unmarshal(body, foundBlog)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal blog object from JSON: %v", err)
	}

	return foundBlog, nil
}

func (c *SpeedyClient) ListBlogs() ([]*blog.Blog, error) {
	var (
		blogs    []*blog.Blog
		contents []byte
		req      *http.Request
		resp     *http.Response
		err      error
	)

	// reader := bytes.NewReader([]byte(""))
	req, err = http.NewRequest(http.MethodGet, c.Host+"/blogs", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to make new request: %v", err)
	}
	resp, err = c.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status code: %v", resp.StatusCode)
	}

	contents, err = io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %v", err)
	}

	if len(contents) == 0 {
		return nil, fmt.Errorf("response body is empty")
	}

	err = json.Unmarshal(contents, &blogs)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal blog objects: %v", err)
	}

	return blogs, nil
}

func (c *SpeedyClient) UploadBlog(newBlog *blog.Blog) error {
	return nil
}
