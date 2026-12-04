# Speedy Blog Pages (speedybp)

SpeedyBP serves a local folder of Markdown files as web pages. Go renders and
sanitizes the Markdown, so the browser needs no JavaScript Markdown
library. The response is an HTML fragment you can open directly or use in your
own layout.

## Serve a local blog

Build with Go 1.23.4 or newer, then point SpeedyBP at your blog folder:

```sh
go build -o speedybp .
mkdir -p my-blog/posts
printf '# My blog\n\n[Hello](/posts/hello)\n' > my-blog/index.md
printf '# Hello\n\nThis was **rendered in Go**.\n' > my-blog/posts/hello.md
./speedybp serve ./my-blog
```

Open [localhost:5555](http://localhost:5555/) or go straight to
[/posts/hello](http://localhost:5555/posts/hello). If you're already in the
blog folder and the executable is on your `PATH`, just run `speedybp serve`.
There is no initialization, upload, or token required for local pages.

| File (relative to the blog folder) | URL |
| --- | --- |
| `index.md` | `/` |
| `about.md` | `/about` |
| `posts/hello.md` | `/posts/hello` |
| `posts/index.md` | `/posts/` |
| `posts/2026/updates.md` | `/posts/2026/updates` |

Link to the browser URL, not the Markdown filename. Frontmatter is optional
and omitted from the HTML; the file path controls the URL even if the
frontmatter has an `id`. SpeedyBP checks for added, edited, moved, or deleted
files once a second and automatically updates the served pages. Refresh your
browser to see the changes; there's no server restart or browser-side script.
If a change can't be loaded, the server logs the error and keeps serving the
last valid version until the problem is fixed.

Use a folder containing only content you intend to publish: all visible
Markdown files under it with a `.md` extension are eligible. Hidden files and
folders, symlinks inside the folder, and non-Markdown files are not served.
Local assets other than the opt-in theme stylesheet need separate hosting.
`/blogs`, `/markdown`, `/status`, and `/_speedybp` are reserved. By default,
Markdown files larger than 10 MiB or two files mapping to the same URL cause
startup to fail with an error.

### Post size limit

Local Markdown files and API post uploads are limited to 10 MiB by default.
To disable only the post size limit:

```sh
speedybp serve ./my-blog --no-post-size-limit
```

This also works with `--store-only` for API uploads. Stylesheets, blog
creation requests, and requests to the standalone Markdown renderer keep
their 1 MiB limits. Leave the post limit enabled unless you trust the
content and know the server has enough memory to render it.

### Try a custom theme

The [Hello World example](examples/hello_world) includes a custom stylesheet:

```sh
./speedybp serve ./examples/hello_world --theme
```

Open [localhost:5555](http://localhost:5555/) to try it. For your own blog, put
a regular `.css` file in the blog folder and pass its path relative to the blog
root. For example, if your stylesheet is `my-blog/themes/forest.css`:

```sh
./speedybp serve ./my-blog --theme=themes/forest.css
```

Use `--theme` by itself for `theme.css`, or `--theme=PATH` to pick another
file. External URLs, absolute paths, paths outside the blog root, and symlinks
are not supported.

SpeedyBP wraps local posts in a complete HTML page and serves only that
stylesheet at `/_speedybp/theme.css`; it does not expose the blog folder as a
static directory. CSS changes hot-reload just like Markdown changes. Without
`--theme`, local posts are still served as HTML fragments.

### Syntax highlighting

Label a fenced code block with a supported language, such as `go` or `bash`,
and SpeedyBP adds syntax markup during server-side rendering. Unlabeled or
unknown languages render as plain code. Themed pages load the built-in
highlighting stylesheet automatically, with no JavaScript. If you embed
rendered HTML fragments, include `/_speedybp/syntax.css` from the service in
your page to display the colors. Posts previously uploaded through the API
need to be republished to get the new syntax markup.

## Optional: publish through the CLI or API

You can also upload posts instead of keeping Markdown in the served folder. To
run with just the published store and no local Markdown discovery:

```sh
export SPEEDYBP_PUBLISH_TOKEN="$(openssl rand -hex 32)"
./speedybp serve ./data --store-only
```

The default listener is `localhost:5555`. To publish from a second terminal,
export the **same** `SPEEDYBP_PUBLISH_TOKEN` there. With no token configured on
the server, publishing and deletion are disabled; existing posts remain
publicly readable. Use HTTPS through a reverse proxy if publishing over a
network, and restrict access to the publish routes if the service is public.

### Publish a post

Create a blog once:

```sh
./speedybp blog new --id my-blog --name "My Blog"
```

Save this as `hello.md`:

```markdown
---
id: hello
title: Hello, world
description: My first post
authors: [Ada]
tags: [go, markdown]
created_at: "2025-01-01"
---

# Hello, world

This post was rendered **on the server**.
```

```sh
./speedybp blog upload --id my-blog --files hello.md
curl http://localhost:5555/blogs/my-blog/posts/hello
curl http://localhost:5555/blogs/my-blog/posts/hello/metadata
```

`blog upload` prints each published URL. Use `--directories ./posts` to search
recursively for `.md` files, or pass multiple files with `--files`. A batch
publishes one file at a time and stops at the first error; earlier uploads stay
published. Pass `--host https://blog.example.com` to target a remote service.
`blog list` and `blog get --id my-blog` return JSON.

The required frontmatter fields are `id` and `title`, both strings. Blog and
post IDs are case-sensitive and must be 1–64 characters: ASCII letters, digits,
hyphens, or underscores, starting with a letter or digit. Optional fields are
`description` (string), `authors`, `tags`, and `footer` (lists of strings), and
`created_at` and `last_updated` (date strings). Omitted dates default to the
time of upload. The Markdown body must not be empty. Republishing the same
post ID replaces its HTML and metadata at the same URL.

Rendered HTML and metadata are stored beneath the data directory passed to
`serve`. Use the same directory after restarting and back it up to preserve
your published posts. Keep the original Markdown separately.

## HTTP API

| Method and path | Result |
| --- | --- |
| `GET /status` | Health check |
| `GET /blogs` | List blogs as JSON |
| `GET /blogs/{blog_id}` | Blog metadata as JSON |
| `POST /blogs/{blog_id}` | Create a blog; optional JSON `name` and `description` |
| `POST /blogs/{blog_id}/posts` | Publish or replace a post; send the Markdown file as `text/markdown` |
| `GET /blogs/{blog_id}/posts/{post_id}` | Stored HTML fragment |
| `GET /blogs/{blog_id}/posts/{post_id}/metadata` | Post frontmatter fields as JSON |
| `DELETE /blogs/{blog_id}/posts/{post_id}` | Delete a post |
| `DELETE /blogs/{blog_id}` | Delete a blog and its posts |

Writes require `Authorization: Bearer <token>`. Uploads are limited to 10 MiB
by default and return `413` if they exceed that limit.
Publish responses include the post path in `Location` and return `201 Created`
for a new post or `200 OK` for an update. A separate `POST /markdown/render`
endpoint accepts JSON with base64-encoded Markdown in `contents` for rendering
without publishing.

Write an `index.md` for a local landing page or post list. Automatic index
generation and a generated table of contents are not implemented yet.

## Tests

```sh
go test ./...
```

The Go integration tests exercise local file routing, hot reload, publishing,
restart persistence, read-only mode, and rejection of invalid uploads.
