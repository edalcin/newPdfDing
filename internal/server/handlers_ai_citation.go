package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/edalcin/newpdfding/internal/citation"
	"github.com/edalcin/newpdfding/internal/store"
	"github.com/go-chi/chi/v5"
)

// ---------------------------------------------------------------------
// POST /api/pdfs/{id}/citation
// ---------------------------------------------------------------------

const citationSystem = `Você extrai dados bibliográficos de um documento PDF para montar a referência dele.
Use somente o que está escrito no trecho fornecido. Nunca complete com conhecimento externo, nunca deduza e nunca invente: o que não estiver escrito fica como string vazia (ou lista vazia).
Os dados são do próprio documento, não das obras que ele cita.

Responda apenas com um objeto JSON, sem markdown e sem explicação, neste formato:
{"type":"","authors":[{"family":"","given":""}],"editors":[{"family":"","given":""}],"title":"","year":"","container":"","volume":"","issue":"","pages":"","edition":"","publisher":"","place":"","thesis_type":"","doi":"","url":""}

- type: article (artigo de periódico), book, chapter (capítulo de livro), conference (trabalho em anais), report (relatório ou documento institucional), thesis (tese, dissertação ou TCC) ou other.
- authors: na ordem do documento. Sobrenome em family, com Júnior, Filho ou Neto junto dele; demais nomes em given. Autor institucional: nome inteiro em family e given vazio.
- editors: organizadores ou editores do livro. Nunca o editor-chefe do periódico.
- title: no idioma original, com o subtítulo depois de ": ". Só a primeira palavra e os nomes próprios com inicial maiúscula.
- year: ano de publicação, quatro dígitos.
- container: nome do periódico, do livro ou dos anais que contém o trabalho.
- pages: intervalo que o trabalho ocupa na publicação, como 10-25, ou o número do artigo. Nunca o total de páginas.
- publisher: editora; em thesis, a universidade.
- place: cidade de publicação. Nunca o endereço dos autores.
- thesis_type: como Tese (Doutorado em Botânica).
- doi e url: do próprio documento.`

// flexString accepts a JSON string, number or null: models return the year
// or the volume as a number now and then.
type flexString string

func (f *flexString) UnmarshalJSON(b []byte) error {
	var v any
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	switch v := v.(type) {
	case string:
		*f = flexString(v)
	case float64:
		*f = flexString(fmt.Sprintf("%.0f", v))
	}
	return nil
}

// parseReference reads the model's answer, tolerating a code fence or prose
// around the JSON object.
func parseReference(out string) (citation.Reference, error) {
	start, end := strings.Index(out, "{"), strings.LastIndex(out, "}")
	if start < 0 || end < start {
		return citation.Reference{}, errors.New("no JSON object in model answer")
	}
	type author struct {
		Family flexString `json:"family"`
		Given  flexString `json:"given"`
	}
	var raw struct {
		Type       flexString `json:"type"`
		Authors    []author   `json:"authors"`
		Editors    []author   `json:"editors"`
		Title      flexString `json:"title"`
		Year       flexString `json:"year"`
		Container  flexString `json:"container"`
		Volume     flexString `json:"volume"`
		Issue      flexString `json:"issue"`
		Pages      flexString `json:"pages"`
		Edition    flexString `json:"edition"`
		Publisher  flexString `json:"publisher"`
		Place      flexString `json:"place"`
		ThesisType flexString `json:"thesis_type"`
		DOI        flexString `json:"doi"`
		URL        flexString `json:"url"`
	}
	if err := json.Unmarshal([]byte(out[start:end+1]), &raw); err != nil {
		return citation.Reference{}, err
	}
	people := func(in []author) []citation.Author {
		var list []citation.Author
		for _, a := range in {
			list = append(list, citation.Author{Family: string(a.Family), Given: string(a.Given)})
		}
		return list
	}
	return citation.Reference{
		Type: string(raw.Type), Authors: people(raw.Authors), Editors: people(raw.Editors),
		Title: string(raw.Title), Year: string(raw.Year), Container: string(raw.Container),
		Volume: string(raw.Volume), Issue: string(raw.Issue), Pages: string(raw.Pages),
		Edition: string(raw.Edition), Publisher: string(raw.Publisher), Place: string(raw.Place),
		ThesisType: string(raw.ThesisType), DOI: string(raw.DOI), URL: string(raw.URL),
	}.Normalize(), nil
}

// appearsIn reports whether an identifier really is in the text, ignoring
// case and the line breaks PDF extraction leaves inside long links.
func appearsIn(text, identifier string) bool {
	squash := func(s string) string { return strings.ToLower(strings.Join(strings.Fields(s), "")) }
	return strings.Contains(squash(text), squash(identifier))
}

// handleAICitation builds the APA and ABNT citations of a document. The model
// only extracts the bibliographic fields; Crossref overrides them when the
// document has a DOI, and package citation writes the text. Nothing is saved
// here: the frontend saves through PATCH /api/pdfs/{id}.
func (s *Server) handleAICitation(w http.ResponseWriter, r *http.Request) {
	model := s.requireTextModel(w)
	if model == "" {
		return
	}

	pdf, err := s.pdfs.GetByID(chi.URLParam(r, "id"))
	if errors.Is(err, store.ErrNotFound) {
		writeJSONError(w, http.StatusNotFound, "pdf not found")
		return
	}
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "internal error")
		return
	}

	body, err := s.textFor(r.Context(), pdf)
	if errors.Is(err, errNoText) {
		writeJSONError(w, http.StatusUnprocessableEntity, "este PDF não tem texto extraível")
		return
	}
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "internal error")
		return
	}
	body = truncateChars(body, aiBodyChars)

	prompt := "Nome do arquivo na biblioteca (pode não ser o título): " + pdf.Name + "\n\nTrecho inicial do documento:\n" + body
	out, err := s.gemini.GenerateText(r.Context(), model, citationSystem, prompt)
	if err != nil {
		log.Printf("warning: gemini citation pdf_id=%s: %v", pdf.ID, err)
		writeJSONError(w, http.StatusBadGateway, "falha ao gerar a citação")
		return
	}
	ref, err := parseReference(out)
	if err != nil {
		log.Printf("warning: gemini citation pdf_id=%s: %v", pdf.ID, err)
		writeJSONError(w, http.StatusBadGateway, "a IA não retornou dados bibliográficos válidos")
		return
	}

	// Um DOI ou link que não está no texto foi inventado pelo modelo.
	if ref.DOI != "" && !appearsIn(body, ref.DOI) {
		ref.DOI = ""
	}
	if ref.URL != "" && !appearsIn(body, ref.URL) {
		ref.URL = ""
	}

	source, notice := "document", ""
	if ref.DOI != "" {
		registered, err := s.crossref.Lookup(r.Context(), ref.DOI)
		switch {
		case errors.Is(err, citation.ErrNotRegistered):
			notice = "O DOI não está no Crossref; os dados vêm só do documento."
		case err != nil:
			log.Printf("warning: crossref pdf_id=%s: %v", pdf.ID, err)
			notice = "Não foi possível consultar o Crossref; os dados vêm só do documento."
		case !citation.SameTitle(ref.Title, registered.Title):
			notice = "O DOI " + ref.DOI + " está registrado com outro título e foi ignorado."
			ref.DOI = ""
		default:
			ref, source = citation.Merge(ref, registered), "crossref"
		}
	}

	missing := ref.Missing()
	if ref.Title == "" {
		ref.Title = pdf.Name
	}
	// A data em que o arquivo entrou na biblioteca é o acesso que se conhece.
	accessed, err := time.Parse(time.RFC3339, pdf.CreatedAt)
	if err != nil {
		accessed = time.Now()
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"citation_apa":  ref.APA(),
		"citation_abnt": ref.ABNT(accessed),
		"missing":       missing,
		"source":        source,
		"notice":        notice,
	})
}
