package blog

import (
	b64 "encoding/base64"
	"fmt"
	"time"

	"github.com/goccy/go-json"
)

type frontmatter map[string]any
type contents []byte
type post struct {
	Id          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Tags        []string  `json:"tags"`
	Authors     []string  `json:"authors"`
	Footer      []string  `json:"footer"`
	CreatedAt   time.Time `json:"created_at"`
	LastUpdated time.Time `json:"last_updated"`
	Contents    []byte    `json:"contents"`
}

func NewPost() post {
	return post{
		Title:       "",
		Description: "",
		Tags:        []string{},
		Authors:     []string{},
		CreatedAt:   time.Now(),
		LastUpdated: time.Now(),
		Contents:    []byte{},
		Footer:      []string{},
	}
}

// Header returns post as a frontmatter map (i.e. map[string]any)
func (p *post) Header() frontmatter {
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

func Encode(post *post) ([]byte, error) {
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

func Decode(encoded []byte) (*post, error) {
	var (
		bytes []byte
		post  *post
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
