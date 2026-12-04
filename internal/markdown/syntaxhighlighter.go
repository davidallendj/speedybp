package markdown

import (
	"bytes"
	"io"
	"strings"

	"github.com/alecthomas/chroma"
	"github.com/alecthomas/chroma/formatters/html"
	"github.com/alecthomas/chroma/lexers"
	"github.com/alecthomas/chroma/styles"
	"github.com/gomarkdown/markdown/ast"
)

var (
	codeFormatter = html.New(html.WithClasses(true), html.ClassPrefix("sbp-"))
	codeStyle     = styles.Get("monokai")
)

// WriteSyntaxCSS writes the styles for the classes emitted by highlightCodeBlock.
func WriteSyntaxCSS(w io.Writer) error {
	return codeFormatter.WriteCSS(w, codeStyle)
}

func highlightCodeBlock(w io.Writer, node ast.Node, entering bool) (ast.WalkStatus, bool) {
	block, ok := node.(*ast.CodeBlock)
	if !ok || !entering || !block.IsFenced {
		return ast.GoToNext, false
	}
	info := strings.Fields(string(block.Info))
	if len(info) == 0 {
		return ast.GoToNext, false
	}
	lexer := lexers.Get(info[0])
	if lexer == nil {
		return ast.GoToNext, false
	}
	tokens, err := chroma.Coalesce(lexer).Tokenise(nil, string(block.Literal))
	if err != nil {
		return ast.GoToNext, false
	}
	var result bytes.Buffer
	if err := codeFormatter.Format(&result, codeStyle, tokens); err != nil {
		return ast.GoToNext, false
	}
	io.WriteString(w, "\n")
	result.WriteTo(w)
	io.WriteString(w, "\n")
	return ast.GoToNext, true
}
