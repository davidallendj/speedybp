# Speedy Blog Pages

This service aims to expedite the process of making a blog by simplifying the conversion of markdown to HTML. There are already plenty of plugins that do that part in JavaScript (like remark), but personally, I found them a bit difficult to get working. Therefore, I decided to make a service in Go that does everything I need it to do, including...

- Upload a single complete Markdown file as input
- Split the frontmatter from the blog post contents
- Generate a TOC using the content headers with links
- Aggregate blog posts metadata to build a blog index page

## Building the Executable

This is done like any typical Go project, so there are no surprises here:

```bash
git clone https://github.com/davidallendj/speedybp
cd speedybp 
go mod tidy && go build 
```

The Docker container copies the binary into the container, so make sure you do the step above before building the container.

```bash
cd speedybp
docker build -t speedybp:testing .
```

## Usage

Start the server to make requests:

```bash
speedybp serve --config config.yaml
```

Upload a markdown file either with the `speedybp` CLI or with `curl`:

```bash

