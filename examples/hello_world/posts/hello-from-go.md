---
title: Hello from Go
description: A first post with optional frontmatter.
authors: [SpeedyBP]
tags: [go, local-blog]
---

# Hello from Go

If you can read this, SpeedyBP turned the local Markdown file into HTML.
The **bold text**, *italics*, and `inline code` don’t need any JavaScript.
The frontmatter at the top of the file is not shown in the rendered page.

## A tiny Go program

The fence below is labeled `go`, so SpeedyBP highlights it on the server.
Run the example with `--theme` to see the colors.

```go
package main

import "fmt"

func main() {
    fmt.Println("Hello from SpeedyBP!")
}
```

An unlabeled fence still renders as plain code:

```
Hello from SpeedyBP!
```

## Try hot reload

1. Keep the server running.
2. Edit the sentence below and save the file.
3. Wait about a second, then refresh this page.

**This is the original hot-reload message.**

[All posts](/posts/) · [Next: A field guide to Markdown](2026/markdown-field-guide)
