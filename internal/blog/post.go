package blog

import (
	b64 "encoding/base64"
	"fmt"
	"maps"
	"time"

	"git.towk2.me/towk/speedybp/internal/util/randomx"

	"github.com/goccy/go-json"
)

func NewPost(id string, metadata Metadata) Post {
	post := Post{
		ID:          randomx.String(12),
		Title:       "",
		Description: "",
		Tags:        []string{},
		Authors:     []string{},
		CreatedAt:   time.Now(),
		LastUpdated: time.Now(),
		Contents:    []byte{},
		Footer:      []string{},
	}
	if id != "" {
		post.ID = id
	}
	if metadata != nil {
		post.MapToHeader(metadata)
	}
	return post
}

func (p *Post) MapToHeader(header map[string]any) {
	keys := maps.Keys(header)
	for key := range keys {
		switch key {
		case "title":
			p.Title = header[key].(string)
		case "description":
			p.Description = header[key].(string)
		case "authors":
			p.Tags = header[key].([]string)
		case "created_at":
			p.CreatedAt = header[key].(time.Time)
		case "last_updated":
			p.LastUpdated = header[key].(time.Time)
		case "contents":
			p.Contents = header[key].([]byte)
		case "footer":
			p.Footer = header[key].([]string)
		}
	}
}

// Header returns post as a frontmatter map (i.e. map[string]any)
func (p *Post) Header() frontmatter {
	return frontmatter{
		"title":        p.Title,
		"descritption": p.Description,
		"tags":         p.Tags,
		"authors":      p.Authors,
		"created_at":   p.CreatedAt,
		"last_updated": p.LastUpdated,
	}
}

// func (p *post)

// ToString converts p.Header() frontmatter to JSON representation.
func (fm *frontmatter) ToString() (string, error) {
	var (
		bytes []byte
		err   error
	)
	bytes, err = json.Marshal(fm)
	if err != nil {
		return "", fmt.Errorf("failed to marshal header: %v", err)
	}
	return string(bytes), nil
}

func Encode(post *Post) ([]byte, error) {
	var (
		bytes []byte
		err   error
	)
	bytes, err = json.Marshal(post)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal post: %v", err)
	}
	return []byte(b64.URLEncoding.EncodeToString(bytes)), nil
}

func Decode(encoded []byte) (*Post, error) {
	var (
		bytes []byte
		post  *Post
		err   error
	)
	bytes, err = b64.URLEncoding.DecodeString(string(encoded))
	if err != nil {
		return nil, fmt.Errorf("failed to decode post: %v", err)
	}
	err = json.Unmarshal(bytes, &post)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal post: %v", err)
	}
	return post, nil
}
