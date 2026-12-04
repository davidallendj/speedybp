package blog

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"
	"time"

	"git.towk2.me/towk/speedybp/internal/markdown"
	"github.com/araddon/dateparse"
)

var validID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,63}$`)

// ValidateID checks an identifier before it is used in a URL or disk path.
func ValidateID(id string) error {
	if !validID.MatchString(id) {
		return fmt.Errorf("ID must be 1–64 ASCII letters, digits, underscores, or hyphens and start with a letter or digit")
	}
	return nil
}

// RenderPost validates a Markdown document and prepares it for publication.
func RenderPost(document []byte) (*Post, error) {
	header, body, err := markdown.ParseHeader(document)
	if err != nil {
		return nil, err
	}
	if len(bytes.TrimSpace(body)) == 0 {
		return nil, fmt.Errorf("a Markdown body is required")
	}
	id, _ := header["id"].(string)
	if err := ValidateID(id); err != nil {
		return nil, fmt.Errorf("frontmatter id: %w", err)
	}
	title, _ := header["title"].(string)
	if strings.TrimSpace(title) == "" {
		return nil, fmt.Errorf("frontmatter title must be a non-empty string")
	}

	post := NewPost(id, nil)
	post.Title = strings.TrimSpace(title)
	if value, ok := header["description"]; ok {
		post.Description, ok = value.(string)
		if !ok {
			return nil, fmt.Errorf("frontmatter description must be a string")
		}
	}
	for _, field := range []struct {
		name string
		dest *[]string
	}{
		{"authors", &post.Authors},
		{"tags", &post.Tags},
		{"footer", &post.Footer},
	} {
		switch value := header[field.name].(type) {
		case nil:
		case []string:
			*field.dest = value
		case []any:
			for _, item := range value {
				text, ok := item.(string)
				if !ok {
					return nil, fmt.Errorf("frontmatter %s must be a list of strings", field.name)
				}
				*field.dest = append(*field.dest, text)
			}
		default:
			return nil, fmt.Errorf("frontmatter %s must be a list of strings", field.name)
		}
	}
	for _, field := range []struct {
		name string
		dest *time.Time
	}{
		{"created_at", &post.CreatedAt},
		{"last_updated", &post.LastUpdated},
	} {
		if value, ok := header[field.name]; ok {
			switch value := value.(type) {
			case time.Time:
				*field.dest = value
				continue
			case string:
				if parsed, err := dateparse.ParseAny(value); err == nil {
					*field.dest = parsed
					continue
				}
			}
			return nil, fmt.Errorf("frontmatter %s must be a valid date", field.name)
		}
	}
	post.HTML = string(markdown.ToHTML(body, true))
	return &post, nil
}
