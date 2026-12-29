package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/edalcin/newpdfding/internal/citation"
	"github.com/edalcin/newpdfding/internal/store"
)

// TestAICitation covers the trust rules of the citation endpoint (a DOI must
// be in the document and registered under the same title) and the life of
// the saved text: generated, saved by PATCH, rendered, hidden from the
// public share.
func TestAICitation(t *testing.T) {
	srv, _ := testServer(t, false)
	var answer string
	gem := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{"candidates": []any{map[string]any{
			"content": map[string]any{"parts": []any{map[string]string{"text": answer}}}}}})
	}))
	defer gem.Close()
	srv.gemini = store.NewGeminiClient("fake-test-key")
	srv.gemini.BaseURL = gem.URL
	srv.gemini.HTTPClient = gem.Client()
	if _, err := srv.settings.Patch(map[string]string{"ai.text_model": "models/fake"}); err != nil {
		t.Fatal(err)
	}

	lookups, crossrefStatus := 0, http.StatusOK
	cr := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		lookups++
		w.WriteHeader(crossrefStatus)
		w.Write([]byte(`{"message":{"type":"journal-article","title":["Orquídeas do Brasil meridional"],"container-title":["Rodriguésia"],"volume":"66","DOI":"10.1590/abc"}}`))
	}))
	defer cr.Close()
	srv.crossref = &citation.Crossref{HTTPClient: cr.Client(), BaseURL: cr.URL}

	ts := httptest.NewTLSServer(srv.Handler())
	defer ts.Close()
	client := httpClientFor(ts)
	login(t, client, ts.URL)
	id := uploadPDF(t, client, ts.URL, "arquivo", "x")["id"].(string)
	if err := srv.pdfs.SetText(id, "Orquídeas do Brasil meridional. doi:10.1590/\nabc"); err != nil {
		t.Fatal(err)
	}

	type result struct {
		APA     string   `json:"citation_apa"`
		ABNT    string   `json:"citation_abnt"`
		Missing []string `json:"missing"`
		Source  string   `json:"source"`
		Notice  string   `json:"notice"`
	}
	generate := func(modelAnswer string) (int, result) {
		answer = modelAnswer
		resp, body := doJSON(t, client, ts.URL, http.MethodPost, "/api/pdfs/"+id+"/citation", nil)
		var out result
		json.Unmarshal(body, &out)
		return resp.StatusCode, out
	}
	const good = "```json\n" + `{"type":"article","title":"Orquídeas do Brasil meridional","year":2015,"authors":[{"family":"Lima","given":"Ana"}],"doi":"10.1590/abc"}` + "\n```"

	status, got := generate(good)
	if status != http.StatusOK || got.Source != "crossref" || !strings.Contains(got.ABNT, "**Rodriguésia**, [s. l.], v. 66, 2015.") {
		t.Fatalf("registered DOI: %d %+v", status, got)
	}
	if strings.Join(got.Missing, ",") != "páginas,local de publicação" {
		t.Errorf("missing = %v", got.Missing)
	}

	_, other := generate(strings.Replace(good, "Orquídeas do Brasil meridional", "Bromélias da serra gaúcha", 1))
	if other.Source != "document" || strings.Contains(other.APA, "doi.org") || other.Notice == "" {
		t.Errorf("DOI of another work must be dropped with a notice: %+v", other)
	}

	crossrefStatus = http.StatusBadGateway
	_, down := generate(good)
	if down.Source != "document" || !strings.Contains(down.APA, "https://doi.org/10.1590/abc") || down.Notice == "" {
		t.Errorf("crossref down must fall back to the document: %+v", down)
	}

	before := lookups
	_, invented := generate(strings.Replace(good, "10.1590/abc", "10.9999/invented", 1))
	if strings.Contains(invented.APA, "invented") || lookups != before {
		t.Errorf("DOI absent from the text must be dropped before any lookup: %+v", invented)
	}

	if status, _ := generate("não sei"); status != http.StatusBadGateway {
		t.Errorf("answer without JSON: status %d", status)
	}

	resp, body := doJSON(t, client, ts.URL, http.MethodPatch, "/api/pdfs/"+id, map[string]any{
		"citation_abnt": "LIMA. **Flora**. DOI: 10.1002/1<17::AID>3.0_x_y <script>x</script>"})
	var saved map[string]any
	json.Unmarshal(body, &saved)
	htmlOut, _ := saved["citation_abnt_html"].(string)
	if resp.StatusCode != http.StatusOK || !strings.Contains(htmlOut, "<strong>Flora</strong>") ||
		!strings.Contains(htmlOut, "1&lt;17::AID&gt;3.0_x_y") || strings.Contains(htmlOut, "<script") {
		t.Errorf("saved citation: %d %q", resp.StatusCode, htmlOut)
	}

	_, body = doJSON(t, client, ts.URL, http.MethodPost, "/api/pdfs/"+id+"/share", nil)
	var share struct{ ID string }
	json.Unmarshal(body, &share)
	resp, body = doJSON(t, client, ts.URL, http.MethodGet, "/api/shared/"+share.ID, nil)
	if resp.StatusCode != http.StatusOK || strings.Contains(string(body), "LIMA") {
		t.Errorf("public share: %d, citation exposed: %s", resp.StatusCode, body)
	}
}
