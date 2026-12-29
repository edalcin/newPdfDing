package citation

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// ErrNotRegistered means Crossref does not know the DOI (it may belong to
// another registration agency, such as DataCite).
var ErrNotRegistered = errors.New("doi not registered at crossref")

const (
	crossrefBaseURL  = "https://api.crossref.org"
	crossrefMaxBytes = 8 << 20 // registros com milhares de referências passam de 1 MB
)

// Crossref looks up the metadata publishers register for a DOI. Only the DOI
// is sent.
type Crossref struct {
	HTTPClient *http.Client
	BaseURL    string // substituído nos testes
}

func NewCrossref() *Crossref {
	return &Crossref{HTTPClient: &http.Client{Timeout: 10 * time.Second}, BaseURL: crossrefBaseURL}
}

type crossrefAuthor struct {
	Family string `json:"family"`
	Given  string `json:"given"`
	Suffix string `json:"suffix"`
	Name   string `json:"name"` // autoria institucional
}

type crossrefDate struct {
	Parts [][]*int `json:"date-parts"`
}

type crossrefWork struct {
	Type           string           `json:"type"`
	Title          []string         `json:"title"`
	Subtitle       []string         `json:"subtitle"`
	Author         []crossrefAuthor `json:"author"`
	Editor         []crossrefAuthor `json:"editor"`
	Container      []string         `json:"container-title"`
	Volume         string           `json:"volume"`
	Issue          string           `json:"issue"`
	Page           string           `json:"page"`
	ArticleNumber  string           `json:"article-number"`
	Edition        string           `json:"edition-number"`
	Publisher      string           `json:"publisher"`
	PublisherPlace string           `json:"publisher-location"`
	PublishedPrint crossrefDate     `json:"published-print"`
	Issued         crossrefDate     `json:"issued"`
	DOI            string           `json:"DOI"`
}

var crossrefTypes = map[string]string{
	"journal-article":     Article,
	"book":                Book,
	"monograph":           Book,
	"edited-book":         Book,
	"reference-book":      Book,
	"book-chapter":        Chapter,
	"book-section":        Chapter,
	"reference-entry":     Chapter,
	"proceedings-article": Conference,
	"report":              Report,
	"dissertation":        Thesis,
}

// Lookup returns the registered metadata of doi, normalized.
func (c *Crossref) Lookup(ctx context.Context, doi string) (Reference, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL+"/works/"+url.PathEscape(doi), nil)
	if err != nil {
		return Reference{}, err
	}
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return Reference{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return Reference{}, ErrNotRegistered
	}
	if resp.StatusCode != http.StatusOK {
		return Reference{}, fmt.Errorf("crossref: status %d", resp.StatusCode)
	}
	var out struct {
		Message crossrefWork `json:"message"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, crossrefMaxBytes)).Decode(&out); err != nil {
		return Reference{}, fmt.Errorf("crossref: decode response: %w", err)
	}
	return out.Message.reference().Normalize(), nil
}

func (w crossrefWork) reference() Reference {
	title := plain(first(w.Title))
	if sub := plain(first(w.Subtitle)); sub != "" && !strings.Contains(strings.ToLower(title), strings.ToLower(sub)) {
		title += ": " + sub
	}
	pages := w.Page
	if pages == "" {
		pages = w.ArticleNumber
	}
	year := w.PublishedPrint.year()
	if year == "" {
		year = w.Issued.year()
	}
	return Reference{
		Type:      crossrefTypes[w.Type],
		Authors:   crossrefAuthors(w.Author),
		Editors:   crossrefAuthors(w.Editor),
		Title:     title,
		Year:      year,
		Container: plain(first(w.Container)),
		Volume:    w.Volume,
		Issue:     w.Issue,
		Pages:     pages,
		Edition:   w.Edition,
		Publisher: plain(w.Publisher),
		Place:     plain(w.PublisherPlace),
		DOI:       w.DOI,
	}
}

func (d crossrefDate) year() string {
	if len(d.Parts) == 0 || len(d.Parts[0]) == 0 || d.Parts[0][0] == nil {
		return ""
	}
	return strconv.Itoa(*d.Parts[0][0])
}

func crossrefAuthors(in []crossrefAuthor) []Author {
	var out []Author
	for _, a := range in {
		if a.Name != "" {
			out = append(out, Author{Family: plain(a.Name)})
			continue
		}
		out = append(out, Author{Family: strings.TrimSpace(plain(a.Family) + " " + plain(a.Suffix)), Given: plain(a.Given)})
	}
	return out
}

func first(s []string) string {
	if len(s) == 0 {
		return ""
	}
	return s[0]
}

var htmlTag = regexp.MustCompile(`</?[a-zA-Z][^>]*>`)

// plain strips the face markup (<i>, <sub>…) and entities Crossref titles
// may carry.
func plain(s string) string { return html.UnescapeString(htmlTag.ReplaceAllString(s, "")) }

// SameTitle reports whether two titles name the same work, tolerating
// differences of case, punctuation and a missing subtitle. It guards against
// a DOI that belongs to a work cited by the document.
func SameTitle(a, b string) bool {
	wa, wb := titleWords(a), titleWords(b)
	if len(wa) > len(wb) {
		wa, wb = wb, wa
	}
	if len(wa) == 0 {
		return false
	}
	common := 0
	for w := range wa {
		if wb[w] {
			common++
		}
	}
	// Títulos de uma ou duas palavras cabem dentro de muitos outros.
	if len(wa) < 3 && len(wb) > 2*len(wa) {
		return false
	}
	return common*10 >= len(wa)*7
}

func titleWords(s string) map[string]bool {
	out := map[string]bool{}
	for _, w := range strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		out[w] = true
	}
	return out
}

// Merge overlays registered metadata on what was read from the document:
// registered values win, gaps keep the document's value. Text registered in
// capitals only is ignored when the document offers an alternative.
func Merge(doc, registered Reference) Reference {
	out := doc
	pick := func(dst *string, v string) {
		if v != "" && (*dst == "" || !allCaps(v)) {
			*dst = v
		}
	}
	pick(&out.Title, registered.Title)
	pick(&out.Container, registered.Container)
	pick(&out.Publisher, registered.Publisher)
	pick(&out.Place, registered.Place)
	for _, f := range []struct{ dst, v *string }{
		{&out.Type, &registered.Type}, {&out.Year, &registered.Year}, {&out.Volume, &registered.Volume},
		{&out.Issue, &registered.Issue}, {&out.Pages, &registered.Pages}, {&out.Edition, &registered.Edition},
		{&out.DOI, &registered.DOI},
	} {
		if *f.v != "" {
			*f.dst = *f.v
		}
	}
	if len(registered.Authors) > 0 && (len(doc.Authors) == 0 || !allCaps(registered.Authors[0].Family)) {
		out.Authors = registered.Authors
	}
	if len(registered.Editors) > 0 {
		out.Editors = registered.Editors
	}
	return out
}

func allCaps(s string) bool {
	return strings.ToUpper(s) == s && strings.ToLower(s) != s && len(s) > 5
}
