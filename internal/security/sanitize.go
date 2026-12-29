package security

import (
	"bytes"
	"html"
	"regexp"

	"github.com/microcosm-cc/bluemonday"
	"github.com/yuin/goldmark"
)

var ugcPolicy = bluemonday.UGCPolicy()

// RenderNotes renders raw Markdown (pdfs.notes) to sanitized HTML. The
// client never receives unsanitized HTML, regardless of what the browser
// trusts via CSP (ver refatoracao/08-seguranca.md, "Validação de entrada").
func RenderNotes(markdown string) (string, error) {
	var buf bytes.Buffer
	if err := goldmark.Convert([]byte(markdown), &buf); err != nil {
		return "", err
	}
	return ugcPolicy.Sanitize(buf.String()), nil
}

var (
	citationBold   = regexp.MustCompile(`\*\*([^*]+)\*\*`)
	citationItalic = regexp.MustCompile(`\*([^*]+)\*`)
)

// RenderCitation renders a citation (pdfs.citation_apa, pdfs.citation_abnt)
// to sanitized HTML. Only **negrito** and *itálico* are markup: full Markdown
// would corrupt references, whose DOIs may hold "<...>" and underscores.
func RenderCitation(text string) string {
	out := html.EscapeString(text)
	out = citationBold.ReplaceAllString(out, "<strong>$1</strong>")
	out = citationItalic.ReplaceAllString(out, "<em>$1</em>")
	return ugcPolicy.Sanitize(out)
}
