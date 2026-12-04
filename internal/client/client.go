package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"git.towk2.me/towk/speedybp/internal/blog"
)

type SpeedyClient struct {
	*http.Client
	Host string `json:"host"`
}

func New(host string) SpeedyClient {
	return SpeedyClient{
		Host: strings.TrimRight(host, "/"),
		Client: &http.Client{
			Timeout: 30 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

func (c *SpeedyClient) GetBlog(ctx context.Context, id string) (*blog.Blog, error) {
	if err := blog.ValidateID(id); err != nil {
		return nil, err
	}
	var result blog.Blog
	_, err := c.request(ctx, http.MethodGet, "/blogs/"+id, "", nil, &result)
	return &result, err
}

func (c *SpeedyClient) ListBlogs(ctx context.Context) ([]*blog.Blog, error) {
	var blogs []*blog.Blog
	_, err := c.request(ctx, http.MethodGet, "/blogs", "", nil, &blogs)
	return blogs, err
}

func (c *SpeedyClient) CreateBlog(ctx context.Context, id, name, description string) (*blog.Blog, error) {
	if err := blog.ValidateID(id); err != nil {
		return nil, err
	}
	data, err := json.Marshal(map[string]string{"name": name, "description": description})
	if err != nil {
		return nil, err
	}
	var result blog.Blog
	_, err = c.request(ctx, http.MethodPost, "/blogs/"+id, "application/json", bytes.NewReader(data), &result)
	return &result, err
}

func (c *SpeedyClient) UploadPost(ctx context.Context, id string, document io.Reader) (string, error) {
	if err := blog.ValidateID(id); err != nil {
		return "", err
	}
	return c.request(ctx, http.MethodPost, "/blogs/"+id+"/posts", "text/markdown", document, nil)
}

func (c *SpeedyClient) request(ctx context.Context, method, path, contentType string, body io.Reader, result any) (string, error) {
	req, err := http.NewRequestWithContext(ctx, method, c.Host+path, body)
	if err != nil {
		return "", err
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
		token := os.Getenv("SPEEDYBP_PUBLISH_TOKEN")
		if token == "" {
			return "", fmt.Errorf("set SPEEDYBP_PUBLISH_TOKEN to publish")
		}
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := c.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		message, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return "", fmt.Errorf("%s: %s", resp.Status, strings.TrimSpace(string(message)))
	}
	if result != nil {
		if err := json.NewDecoder(resp.Body).Decode(result); err != nil {
			return "", fmt.Errorf("read server response: %w", err)
		}
	} else {
		io.Copy(io.Discard, resp.Body)
	}
	if resp.Header.Get("Location") != "" {
		location, err := resp.Location()
		if err != nil {
			return "", err
		}
		return location.String(), nil
	}
	return "", nil
}
