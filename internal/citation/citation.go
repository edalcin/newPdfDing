// Package citation turns bibliographic data into APA (7th edition) and ABNT
// (NBR 6023:2018) references. The language model only fills in Reference;
// the text of the citation is always assembled here, so the formatting rules
// are deterministic and testable without any AI.
//
// The output marks typographic emphasis with *itálico* and **negrito** (see
// security.RenderCitation).
package citation

import (
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Document types understood by the formatters. Anything else is formatted as
// a standalone work, like Book.
const (
	Article    = "article"
	Book       = "book"
	Chapter    = "chapter"
	Conference = "conference"
	Report     = "report"
	Thesis     = "thesis"
	Other      = "other"
)

// Author is a person (Family + Given) or an institution (only Family).
type Author struct {
	Family string
	Given  string
}

// Reference is the bibliographic description of one document. An empty field
// means "not found": the formatters never guess.
type Reference struct {
	Type       string
	Authors    []Author
	Editors    []Author
	Title      string // "título: subtítulo"
	Year       string
	Container  string // periódico, livro ou anais que contém o trabalho
	Volume     string
	Issue      string
	Pages      string // "10-20", ou número do artigo ("e12345")
	Edition    string // só o número
	Publisher  string // editora, ou a universidade em Thesis
	Place      string
	ThesisType string // "Tese (Doutorado em Botânica)"
	DOI        string // sem prefixo de URL
	URL        string
}

var (
	spaces      = regexp.MustCompile(`\s+`)
	yearPattern = regexp.MustCompile(`\b(1[4-9]|20)\d{2}\b`)
	doiPattern  = regexp.MustCompile(`(?i)10\.\d{4,9}/\S+`)
	dashes      = regexp.MustCompile(`\s*[-‐‑‒–—]+\s*`)
	digits      = regexp.MustCompile(`\d+`)
)

// clean collapses whitespace and drops asterisks, which are reserved for the
// emphasis marks the formatters add.
func clean(s string) string {
	return strings.TrimSpace(spaces.ReplaceAllString(strings.ReplaceAll(s, "*", ""), " "))
}

// Normalize returns r with every field in the canonical form the formatters
// expect. Values that don't look like what the field holds become empty.
func (r Reference) Normalize() Reference {
	for _, f := range []*string{&r.Title, &r.Container, &r.Volume, &r.Issue, &r.Publisher, &r.Place, &r.ThesisType, &r.URL} {
		*f = clean(*f)
	}
	r.Title = strings.TrimSuffix(r.Title, ".")
	r.Type = strings.ToLower(clean(r.Type))
	r.Year = yearPattern.FindString(r.Year)
	r.Pages = dashes.ReplaceAllString(clean(r.Pages), "-")
	r.Edition = digits.FindString(r.Edition)
	if r.Edition == "1" { // as duas normas omitem a primeira edição
		r.Edition = ""
	}
	r.DOI = strings.ToLower(strings.TrimRight(doiPattern.FindString(r.DOI), ".,;"))
	if !strings.HasPrefix(r.URL, "https://") && !strings.HasPrefix(r.URL, "http://") {
		r.URL = ""
	}
	r.Authors = cleanAuthors(r.Authors)
	r.Editors = cleanAuthors(r.Editors)
	return r
}

func cleanAuthors(in []Author) []Author {
	var out []Author
	for _, a := range in {
		a = Author{Family: clean(a.Family), Given: clean(a.Given)}
		if a.Family == "" {
			a = Author{Family: a.Given}
		}
		if a.Family != "" {
			out = append(out, a)
		}
	}
	return out
}

// Missing lists, in Portuguese, the elements the standards ask for in this
// type of document that were not found.
func (r Reference) Missing() []string {
	out := []string{}
	need := func(value, label string) {
		if value == "" {
			out = append(out, label)
		}
	}
	if len(r.Authors) == 0 && !(r.standalone() && len(r.Editors) > 0) {
		out = append(out, "autor")
	}
	need(r.Title, "título")
	need(r.Year, "ano")
	switch r.Type {
	case Article:
		need(r.Container, "periódico")
		need(r.Volume, "volume")
		need(r.Pages, "páginas")
	case Chapter:
		need(r.Container, "título do livro")
		need(r.Pages, "páginas")
		need(r.Publisher, "editora")
	case Conference:
		need(r.Container, "título dos anais")
		need(r.Pages, "páginas")
		need(r.Publisher, "editora")
	case Thesis:
		need(r.ThesisType, "tipo do trabalho acadêmico")
		need(r.Publisher, "instituição")
	default:
		need(r.Publisher, "editora")
	}
	need(r.Place, "local de publicação")
	return out
}

// standalone reports whether the document is cited on its own, not as part
// of a journal, book or proceedings.
func (r Reference) standalone() bool {
	return r.Type != Article && r.Type != Chapter && r.Type != Conference
}

// sentence ends s with a period unless it already ends a sentence.
func sentence(s string) string {
	last := strings.TrimRight(s, "*") // a pontuação pode estar dentro do destaque
	if last == "" || strings.ContainsAny(last[len(last)-1:], ".?!") {
		return s
	}
	return s + "."
}

func join(parts ...string) string      { return joinWith(" ", parts) }
func joinComma(parts ...string) string { return joinWith(", ", parts) }

// joinWith joins the non-empty parts.
func joinWith(sep string, parts []string) string {
	var kept []string
	for _, p := range parts {
		if p != "" {
			kept = append(kept, p)
		}
	}
	return strings.Join(kept, sep)
}

func italic(s string) string { return wrap(s, "*") }
func bold(s string) string   { return wrap(s, "**") }

func wrap(s, mark string) string {
	if s == "" {
		return ""
	}
	return mark + s + mark
}

func isWord(s string) bool {
	first, _ := utf8.DecodeRuneInString(s)
	return unicode.IsLetter(first)
}

// ---------------------------------------------------------------------
// APA, 7ª edição
// ---------------------------------------------------------------------

// APA formats r as a reference list entry.
func (r Reference) APA() string {
	authors, role := r.Authors, ""
	if len(authors) == 0 && r.standalone() && len(r.Editors) > 0 {
		authors, role = r.Editors, " "+apaEditorRole(r.Editors)
	}
	year := r.Year
	if year == "" {
		year = "s.d."
	}
	date := "(" + year + ")."

	title := r.Title
	if r.standalone() {
		title = italic(title)
		if r.Edition != "" {
			title += " (" + r.Edition + "ª ed.)"
		}
		if r.Type == Thesis {
			if detail := joinComma(r.ThesisType, r.Publisher); detail != "" {
				title += " [" + detail + "]"
			}
		}
	}
	title = sentence(title)

	head := join(title, date) // sem autor, a entrada é pelo título
	if len(authors) > 0 {
		head = join(sentence(apaAuthors(authors)+role), date, title)
	}

	var source string
	switch {
	case r.Type == Article:
		volume := italic(r.Volume)
		if r.Issue != "" {
			volume += "(" + r.Issue + ")"
		}
		source = joinComma(italic(r.Container), volume, apaPages(r.Pages))
	case !r.standalone() && r.Container != "":
		source = "In "
		if len(r.Editors) > 0 {
			source += apaEditors(r.Editors) + " " + apaEditorRole(r.Editors) + ", "
		}
		source += italic(r.Container)
		if r.Pages != "" {
			label := "p."
			if strings.Contains(r.Pages, "-") {
				label = "pp."
			}
			source += " (" + label + " " + apaPages(r.Pages) + ")"
		}
	}
	publisher := r.Publisher
	if r.Type == Article || r.Type == Thesis ||
		(len(authors) == 1 && strings.EqualFold(authors[0].Family, publisher)) {
		publisher = "" // já dito, ou não faz parte da referência
	}

	link := r.URL
	if r.DOI != "" {
		link = "https://doi.org/" + r.DOI
	}
	return join(head, sentence(source), sentence(publisher), link)
}

func apaPages(p string) string { return strings.ReplaceAll(p, "-", "–") }

func apaEditorRole(eds []Author) string {
	if len(eds) > 1 {
		return "(Eds.)"
	}
	return "(Ed.)"
}

// apaAuthors lists up to 20 authors; beyond that, the first 19, an ellipsis
// and the last one.
func apaAuthors(authors []Author) string {
	names := make([]string, len(authors))
	for i, a := range authors {
		names[i] = joinComma(a.Family, initials(a.Given))
	}
	switch n := len(names); {
	case n == 1:
		return names[0]
	case n > 20:
		return strings.Join(names[:19], ", ") + ", . . . " + names[n-1]
	default:
		return strings.Join(names[:n-1], ", ") + ", & " + names[n-1]
	}
}

// apaEditors lists the editors of a containing book, initials first.
func apaEditors(eds []Author) string {
	names := make([]string, len(eds))
	for i, e := range eds {
		names[i] = join(initials(e.Given), e.Family)
	}
	switch n := len(names); n {
	case 1:
		return names[0]
	case 2:
		return names[0] + " & " + names[1]
	default:
		return strings.Join(names[:n-1], ", ") + ", & " + names[n-1]
	}
}

// initials abbreviates given names: "Jean-Pierre M.T. da" -> "J.-P. M. T. da".
// Lowercase particles stay whole.
func initials(given string) string {
	var out []string
	for _, word := range strings.Fields(strings.ReplaceAll(given, ".", ". ")) {
		word = strings.TrimSuffix(word, ".")
		if !isWord(word) {
			continue
		}
		if first, _ := utf8.DecodeRuneInString(word); unicode.IsLower(first) {
			out = append(out, word)
			continue
		}
		var parts []string
		for _, part := range strings.Split(word, "-") {
			if part != "" {
				first, _ := utf8.DecodeRuneInString(part)
				parts = append(parts, string(unicode.ToUpper(first))+".")
			}
		}
		out = append(out, strings.Join(parts, "-"))
	}
	return strings.Join(out, " ")
}

// ---------------------------------------------------------------------
// ABNT NBR 6023:2018
// ---------------------------------------------------------------------

var abntMonths = [...]string{"jan.", "fev.", "mar.", "abr.", "maio", "jun.", "jul.", "ago.", "set.", "out.", "nov.", "dez."}

// ABNT formats r as a reference. accessed is the date the document was
// obtained; it is only used when the reference carries a URL.
func (r Reference) ABNT(accessed time.Time) string {
	year := r.Year
	if year == "" {
		year = "[s. d.]"
	}

	var body string
	switch {
	case r.Type == Article:
		place := r.Place
		if place == "" {
			place = "[s. l.]"
		}
		body = join(
			r.abntHead(false),
			sentence(joinComma(bold(r.Container), place, prefixed("v. ", r.Volume), prefixed("n. ", r.Issue), abntPages(r.Pages), year)),
		)
	case r.Type == Thesis:
		work := r.ThesisType
		if work == "" {
			work = "Trabalho acadêmico"
		}
		if r.Publisher != "" {
			work += " – " + r.Publisher
		}
		body = join(r.abntHead(true), year+".", sentence(joinComma(work, r.Place, year)))
	case !r.standalone():
		var in string
		if len(r.Editors) > 0 {
			in = abntAuthors(r.Editors) + " (org.). " + sentence(abntTitle(r.Container))
		} else if r.Container != "" {
			in = sentence(titleEntry(r.Container))
		}
		if in != "" {
			in = "In: " + in
		}
		body = join(r.abntHead(false), in, r.abntImprint(year), sentence(abntPages(r.Pages)))
	default:
		body = join(r.abntHead(true), r.abntEdition(), r.abntImprint(year))
	}

	if r.DOI != "" {
		return join(body, "DOI: https://doi.org/"+r.DOI+".")
	}
	if r.URL != "" {
		return join(body, fmt.Sprintf("Disponível em: %s. Acesso em: %d %s %d.",
			r.URL, accessed.Day(), abntMonths[accessed.Month()-1], accessed.Year()))
	}
	return body
}

// abntHead is "AUTORES. Título." — or the title alone, with its first word in
// capitals and no emphasis, when nobody signs the document.
func (r Reference) abntHead(emphasize bool) string {
	authors := ""
	if len(r.Authors) > 0 {
		authors = sentence(abntAuthors(r.Authors))
	} else if r.standalone() && len(r.Editors) > 0 {
		authors = abntAuthors(r.Editors) + " (org.)."
	}
	if authors == "" {
		return sentence(titleEntry(r.Title))
	}
	title := r.Title
	if emphasize {
		title = abntTitle(title)
	}
	return join(authors, sentence(title))
}

func (r Reference) abntEdition() string {
	if r.Edition == "" {
		return ""
	}
	return r.Edition + ". ed."
}

func (r Reference) abntImprint(year string) string {
	switch {
	case r.Place == "" && r.Publisher == "":
		return "[S. l.: s. n.], " + sentence(year)
	case r.Place == "":
		return "[S. l.]: " + r.Publisher + ", " + sentence(year)
	case r.Publisher == "":
		return r.Place + ": [s. n.], " + sentence(year)
	}
	return r.Place + ": " + r.Publisher + ", " + sentence(year)
}

// abntTitle emphasizes the title but not the subtitle.
func abntTitle(title string) string {
	if main, sub, ok := strings.Cut(title, ": "); ok {
		return bold(main) + ": " + sub
	}
	return bold(title)
}

// abntAuthors lists up to three authors; from four on, the first and et al.
func abntAuthors(authors []Author) string {
	names := make([]string, len(authors))
	for i, a := range authors {
		names[i] = joinComma(strings.ToUpper(a.Family), a.Given)
	}
	if len(names) > 3 {
		return names[0] + " *et al.*"
	}
	return strings.Join(names, "; ")
}

// titleEntry capitalizes the first word of a title used as the entry, plus
// any article or short word before it.
func titleEntry(title string) string {
	words := strings.Split(title, " ")
	for i, w := range words {
		words[i] = strings.ToUpper(w)
		if utf8.RuneCountInString(w) > 3 {
			break
		}
	}
	return strings.Join(words, " ")
}

// abntPages adds "p." to page numbers, not to article numbers ("e12345").
func abntPages(p string) string {
	if p == "" || isWord(p) {
		return p
	}
	return "p. " + p
}

func prefixed(prefix, s string) string {
	if s == "" {
		return ""
	}
	return prefix + s
}
