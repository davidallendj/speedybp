# Speedy Blog Pages (speedybp)

The `speedybp` service aims to expedite and streamline the process of making a blog by simplifying the conversion of markdown to ready-to-use HTML. This service works great if you don't want to use filesystem routing for your blog and if you're already knee-deep into the micro-service architecture with OCI containers.

There are already plenty of plugins that do "markdown-to-HTML" part in JavaScript (like remark), but personally, I found them a bit difficult and tedious to set up. So... I decided why not make an easy-to-use simple service in Go that does everything I need it to do, including...

## Features

- Upload a single complete Markdown file as input
- Split the frontmatter from the blog post contents
- Generate a TOC using the content headers with links
- Aggregate blog posts metadata to build a blog index page
- Host content as a micro-service without the need for JavaScript

## Building the Executable

This is done like any typical Go project, so there are no surprises here:

```bash
git clone https://git.towk2.me/towk/speedybp
cd speedybp
go mod tidy && go build
```

The Docker container copies the binary into the container, so make sure you do the step above before building the container.

```bash
cd speedybp
docker build -t speedybp:testing .
```

## Usage

The service is started as a server and listen for requests:

```bash
speedybp serve --config config.yaml
```

### Uploading a Blog or Post

Upload a single markdown file or an entire blog either with the `speedybp` CLI or with `curl`.

For a blog, first we initialize a directory telling the service that this directory contains a blog. We can specify an `--id` or let the service generate one for us. Keep in mind that ID must not conflict with existing blogs.

```bash
speedybp blog init path/to/blog/directory
speedybp blog --id my-new-blog path/to/blog/directory
# ...or...
cd path/to/blog/directory
speedybp blog init
```

Next, upload the contents of the blog to the `speedybp` service. This will invoke a recursive search for `*.md` in all of the sub-directories of the specified path.

```bash
speedy blog upload path/to/blog/directory
# ...or...
cd path/to/blog/directory
speedybp blog upload
```

To add a single post to our new blog later, we can use the `post` subcommand.

```bash
speedybp blog --id my-new-blog post path/to/post/markdown.md
#...or...
cd path/to/blog/directory
speedybp blog post new path/to/post/markdown.md
```

This will upload the post and use the frontmatter metadata to set the `title`, `description`, `timestamp`, `authors`, and more in the service. See the ["What is a blog post?"](#what-is-a-blog-post) section for more information.

> [!NOTE]
> If you're currently working in the blog post directory that you initialized before, there is no need to specify the ID.

## Configuration

## What is a Blog Post?

A blog post is composed several parts that is parsed from the post's frontmatter:

```go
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
```

Each blog post MUST be associated with an existing blog.
