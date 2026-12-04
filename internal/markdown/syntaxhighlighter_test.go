package markdown

import (
	"bytes"
	"strings"
	"testing"
)

func TestSyntaxHighlighting(t *testing.T) {
	doc := []byte("```go\npackage main\nvar s = \"<script>\"\n```\n\n" +
		"<script>alert(1)</script>\n\n<pre class=\"unrelated\">text</pre>\n")
	rendered := string(ToHTML(doc, true))
	for _, want := range []string{`class="sbp-chroma"`, `class="sbp-kd"`, `&lt;script&gt;`} {
		if !strings.Contains(rendered, want) {
			t.Fatalf("expected %q in %s", want, rendered)
		}
	}
	for _, unwanted := range []string{"<script>", `class="unrelated"`, `style="`} {
		if strings.Contains(rendered, unwanted) {
			t.Fatalf("unexpected %q in %s", unwanted, rendered)
		}
	}
	var css bytes.Buffer
	if err := WriteSyntaxCSS(&css); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(css.String(), ".sbp-chroma .sbp-kd") {
		t.Fatal("generated CSS does not style the highlighted Go token")
	}
}

func TestUnknownAndUnlabeledFencesStayPlain(t *testing.T) {
	for _, language := range []string{"not-a-real-language", ""} {
		doc := []byte("```" + language + "\n<text>\n```\n")
		rendered := string(ToHTML(doc, true))
		if !strings.Contains(rendered, "<pre><code>&lt;text&gt;") || strings.Contains(rendered, "sbp-") {
			t.Fatalf("expected plain code for %q, got %s", language, rendered)
		}
	}
}
