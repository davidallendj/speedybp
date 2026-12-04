package server_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"git.towk2.me/towk/speedybp/internal/blog"
	"git.towk2.me/towk/speedybp/internal/client"
	"git.towk2.me/towk/speedybp/internal/server"
)

func TestPublishingSurvivesRestart(t *testing.T) {
	root := t.TempDir()
	t.Setenv("SPEEDYBP_PUBLISH_TOKEN", "test-token")
	start := func() *httptest.Server {
		s := server.New("")
		s.RootPath = root
		httpServer := httptest.NewServer(routesForTest(t, s))
		t.Cleanup(httpServer.Close)
		return httpServer
	}
	first := start()
	c := client.New(first.URL)
	ctx := context.Background()
	created, err := c.CreateBlog(ctx, "test", "Test Blog", "A description")
	if err != nil || created.Name != "Test Blog" {
		t.Fatalf("create blog: %+v, %v", created, err)
	}
	if _, err := c.CreateBlog(ctx, "test", "Duplicate", ""); err == nil || !strings.Contains(err.Error(), "409") {
		t.Fatalf("duplicate blog: %v", err)
	}

	const document = `---
id: intro
title: Intro
authors: [Ada]
tags: [go]
created_at: "2025-01-01"
---
# Welcome

Hello **world**.

<script>alert('no')</script>
`
	const path = "/blogs/test/posts/intro"
	location, err := c.UploadPost(ctx, "test", strings.NewReader(document))
	if err != nil || location != first.URL+path {
		t.Fatalf("publish: %q, %v", location, err)
	}
	first.Close()

	t.Setenv("SPEEDYBP_PUBLISH_TOKEN", "")
	restarted := start()
	c = client.New(restarted.URL)
	b, err := c.GetBlog(ctx, "test")
	if err != nil || b.Name != "Test Blog" || b.Description != "A description" {
		t.Fatalf("get blog after restart: %+v, %v", b, err)
	}
	blogs, err := c.ListBlogs(ctx)
	if err != nil || len(blogs) != 1 || blogs[0].ID != "test" {
		t.Fatalf("list blogs: %+v, %v", blogs, err)
	}
	get := func(path string) *http.Response {
		t.Helper()
		resp, err := restarted.Client().Get(restarted.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { resp.Body.Close() })
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("GET %s: %s", path, resp.Status)
		}
		return resp
	}
	resp := get(path)
	html, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if contentType := resp.Header.Get("Content-Type"); contentType != "text/html; charset=utf-8" {
		t.Fatalf("Content-Type = %q", contentType)
	}
	if !strings.Contains(string(html), `<h1 id="welcome">Welcome</h1>`) ||
		!strings.Contains(string(html), `<strong>world</strong>`) || strings.Contains(string(html), "<script") {
		t.Fatalf("unexpected HTML: %s", html)
	}

	var meta blog.Post
	if err := json.NewDecoder(get(path + "/metadata").Body).Decode(&meta); err != nil {
		t.Fatal(err)
	}
	if meta.Title != "Intro" || meta.HTML != "" || len(meta.Authors) != 1 || meta.Authors[0] != "Ada" ||
		len(meta.Tags) != 1 || meta.Tags[0] != "go" || meta.CreatedAt.Year() != 2025 {
		t.Fatalf("unexpected metadata: %+v", meta)
	}
}

func TestPublishingRejectsInvalidRequests(t *testing.T) {
	t.Setenv("SPEEDYBP_PUBLISH_TOKEN", "test-token")
	s := server.New("")
	s.RootPath = t.TempDir()
	routes := routesForTest(t, s)
	request := func(handler http.Handler, method, url, token, contentType, body string, status int) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, url, strings.NewReader(body))
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		req.Header.Set("Content-Type", contentType)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		if w.Code != status {
			t.Fatalf("%s %s: got %d, want %d (%s)", method, url, w.Code, status, w.Body.String())
		}
		return w
	}
	const blogURL = "/blogs/test"
	const postsURL = blogURL + "/posts"
	const doc = "---\nid: intro\ntitle: Intro\n---\n# Heading"
	request(routes, "POST", blogURL, "", "", "", 401)
	request(routes, "POST", blogURL, "wrong", "", "", 401)
	request(routes, "POST", blogURL, "test-token", "", "", 201)
	request(routes, "POST", postsURL, "test-token", "application/json", doc, 415)
	request(routes, "POST", postsURL, "test-token", "text/markdown", "# No frontmatter", 400)
	oversized := request(routes, "POST", postsURL, "test-token", "text/markdown", strings.Repeat("x", (10<<20)+1), 413)
	if !strings.Contains(oversized.Body.String(), "10 MiB") {
		t.Fatalf("unexpected upload limit response: %s", oversized.Body.String())
	}
	request(routes, "POST", "/blogs/missing/posts", "test-token", "text/markdown", doc, 404)
	request(routes, "GET", postsURL+"/intro", "", "", "", 404)
	request(routes, "POST", postsURL, "test-token", "text/markdown", doc, 201)
	request(routes, "POST", postsURL, "test-token", "text/markdown", doc+"\n\nChanged.", 200)
	updated := request(routes, "GET", postsURL+"/intro", "", "", "", 200)
	if !strings.Contains(updated.Body.String(), "Changed.") {
		t.Fatalf("updated body: %s", updated.Body.String())
	}
	request(routes, "DELETE", postsURL+"/intro", "", "", "", 401)
	request(routes, "DELETE", postsURL+"/intro", "test-token", "", "", 204)
	request(routes, "GET", postsURL+"/intro", "", "", "", 404)

	t.Setenv("SPEEDYBP_PUBLISH_TOKEN", "")
	readOnly := server.New("")
	readOnly.RootPath = s.RootPath
	readOnlyRoutes := routesForTest(t, readOnly)
	request(readOnlyRoutes, "DELETE", blogURL, "test-token", "", "", 403)
	request(readOnlyRoutes, "GET", blogURL, "", "", "", 200)
}

func routesForTest(t *testing.T, s *server.Server) http.Handler {
	t.Helper()
	routes, err := s.Routes()
	if err != nil {
		t.Fatal(err)
	}
	return routes
}
