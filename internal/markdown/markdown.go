package markdown

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/adrg/frontmatter"
	"github.com/gomarkdown/markdown"
	"github.com/gomarkdown/markdown/ast"
	"github.com/gomarkdown/markdown/html"
	"github.com/gomarkdown/markdown/parser"
	"github.com/microcosm-cc/bluemonday"
)

var renderPolicy = func() *bluemonday.Policy {
	p := bluemonday.UGCPolicy()
	p.AllowAttrs("class").Matching(regexp.MustCompile(`^sbp-chroma$`)).OnElements("pre")
	p.AllowAttrs("class").Matching(regexp.MustCompile(`^sbp-[a-zA-Z0-9]+$`)).OnElements("span")
	return p
}()

func ToHTML(contents []byte, sanitize bool) []byte {
	var (
		// create markdown parser with extensions
		extensions = parser.CommonExtensions | parser.AutoHeadingIDs | parser.NoEmptyLineBeforeBlock

		// create HTML renderer with extensions
		htmlFlags = html.CommonFlags | html.HrefTargetBlank
		opts      = html.RendererOptions{Flags: htmlFlags, RenderNodeHook: highlightCodeBlock}
		renderer  = html.NewRenderer(opts)

		p   = parser.NewWithExtensions(extensions)
		doc = p.Parse(contents)
	)

	output := markdown.Render(doc, renderer)
	if sanitize {
		return renderPolicy.SanitizeBytes(output)
	}
	return output
}

func Parse(contents []byte) ast.Node {
	// create markdown parser with extensions
	extensions := parser.CommonExtensions | parser.AutoHeadingIDs | parser.NoEmptyLineBeforeBlock
	p := parser.NewWithExtensions(extensions)
	return p.Parse(contents)
}

// ParseHeader extracts the frontmatter into a map from its contents.
func ParseHeader(contents []byte) (map[string]any, []byte, error) {
	var (
		header map[string]any
		err    error
	)

	// parse the frontmatter and extract from contents
	contents, err = frontmatter.Parse(strings.NewReader(string(contents)), &header)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to parse frontmatter: %v", err)
	}

	return header, contents, nil
}
