package blog

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

func TestBlogPersistence(t *testing.T) {
	root := filepath.Join(t.TempDir(), "test")
	b := NewBlog("test", root)
	b.Name = "Test blog"
	if err := b.Init(); err != nil {
		t.Fatal(err)
	}
	if err := b.Init(); !errors.Is(err, ErrExists) {
		t.Fatalf("second init: %v", err)
	}
	if err := b.SavePost(&Post{ID: "intro", HTML: "<p>Hello</p>"}); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.ID != b.ID || loaded.Name != b.Name || loaded.RootPath != root {
		t.Fatalf("loaded blog = %+v", loaded)
	}
	post, err := loaded.LoadPost("intro")
	if err != nil {
		t.Fatal(err)
	}
	if post.HTML != "<p>Hello</p>" {
		t.Fatalf("HTML = %q", post.HTML)
	}
}

func TestRenderPostValidation(t *testing.T) {
	cases := []struct {
		name, document, wantError string
	}{
		{"missing frontmatter", "# Heading", "frontmatter id"},
		{"invalid YAML", "---\nid: [\n---\n# Heading", "failed to parse"},
		{"invalid ID", "---\nid: '../intro'\ntitle: Intro\n---\n# Heading", "frontmatter id"},
		{"invalid title", "---\nid: intro\ntitle: 1\n---\n# Heading", "title"},
		{"invalid tags", "---\nid: intro\ntitle: Intro\ntags: [1]\n---\n# Heading", "tags"},
		{"invalid date", "---\nid: intro\ntitle: Intro\ncreated_at: never\n---\n# Heading", "created_at"},
		{"empty body", "---\nid: intro\ntitle: Intro\n---\n  ", "body"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := RenderPost([]byte(tc.document))
			if err == nil || !strings.Contains(err.Error(), tc.wantError) {
				t.Fatalf("error = %v; want %q", err, tc.wantError)
			}
		})
	}
}
