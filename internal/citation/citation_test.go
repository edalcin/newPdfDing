package citation

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"
)

var accessed = time.Date(2026, 12, 29, 0, 0, 0, 0, time.UTC)

func people(names ...string) []Author {
	var out []Author
	for i := 0; i+1 < len(names); i += 2 {
		out = append(out, Author{Family: names[i], Given: names[i+1]})
	}
	return out
}

func TestFormats(t *testing.T) {
	many := []Author{}
	for range 21 {
		many = append(many, Author{Family: "Silva", Given: "Ana"})
	}
	many[20].Family = "Zappi"

	for name, tc := range map[string]struct {
		ref       Reference
		apa, abnt string
	}{
		"article": {
			Reference{Type: "article", Authors: people("Zappi", "Daniela C.", "Souza", "Jean-Pierre M.T. da"), Title: "Growing knowledge: an overview",
				Year: "2015", Container: "Rodriguésia", Volume: "66", Issue: "4", Pages: "1085–1113", Place: "Rio de Janeiro", DOI: "https://doi.org/10.1590/2175-7860201566411"},
			"Zappi, D. C., & Souza, J.-P. M. T. da. (2015). Growing knowledge: an overview. *Rodriguésia*, *66*(4), 1085–1113. https://doi.org/10.1590/2175-7860201566411",
			"ZAPPI, Daniela C.; SOUZA, Jean-Pierre M.T. da. Growing knowledge: an overview. **Rodriguésia**, Rio de Janeiro, v. 66, n. 4, p. 1085-1113, 2015. DOI: https://doi.org/10.1590/2175-7860201566411.",
		},
		"article with nothing but a title": {
			Reference{Type: "article", Title: "Os grãos do cerrado"},
			"Os grãos do cerrado. (s.d.).",
			"OS GRÃOS do cerrado. [s. l.], [s. d.].",
		},
		"book, four authors, second edition": {
			Reference{Type: "book", Authors: people("Lima", "Ana", "Reis", "Bia", "Melo", "Caio", "Dias", "Davi"), Title: "Botânica: uma introdução", Year: "2001", Edition: "2ª", Publisher: "Edusp", Place: "São Paulo"},
			"Lima, A., Reis, B., Melo, C., & Dias, D. (2001). *Botânica: uma introdução* (2ª ed.). Edusp.",
			"LIMA, Ana *et al.* **Botânica**: uma introdução. 2. ed. São Paulo: Edusp, 2001.",
		},
		"institutional report without imprint": {
			Reference{Type: "report", Authors: people("Jardim Botânico do Rio de Janeiro", ""), Title: "Política de dados", Year: "2021", URL: "https://www.gov.br/jbrj/politica"},
			"Jardim Botânico do Rio de Janeiro. (2021). *Política de dados*. https://www.gov.br/jbrj/politica",
			"JARDIM BOTÂNICO DO RIO DE JANEIRO. **Política de dados**. [S. l.: s. n.], 2021. Disponível em: https://www.gov.br/jbrj/politica. Acesso em: 29 dez. 2026.",
		},
		"chapter in edited book": {
			Reference{Type: "chapter", Authors: people("Lima", "Ana"), Editors: people("Reis", "Bia", "Melo", "Caio"), Title: "Orquídeas?", Year: "1999", Container: "Flora: guia", Pages: "10-20", Publisher: "Edusp"},
			"Lima, A. (1999). Orquídeas? In B. Reis & C. Melo (Eds.), *Flora: guia* (pp. 10–20). Edusp.",
			"LIMA, Ana. Orquídeas? In: REIS, Bia; MELO, Caio (org.). **Flora**: guia. [S. l.]: Edusp, 1999. p. 10-20.",
		},
		"thesis": {
			Reference{Type: "thesis", Authors: people("Lima", "Ana"), Title: "Orquídeas", Year: "2010", Publisher: "UFRJ", Place: "Rio de Janeiro", ThesisType: "Tese (Doutorado em Botânica)"},
			"Lima, A. (2010). *Orquídeas* [Tese (Doutorado em Botânica), UFRJ].",
			"LIMA, Ana. **Orquídeas**. 2010. Tese (Doutorado em Botânica) – UFRJ, Rio de Janeiro, 2010.",
		},
		"article number, 21 authors": {
			Reference{Type: "article", Authors: many, Title: "T", Year: "2020", Container: "PLoS ONE", Volume: "3", Pages: "e123", Place: "San Francisco"},
			"Silva, A., Silva, A., Silva, A., Silva, A., Silva, A., Silva, A., Silva, A., Silva, A., Silva, A., Silva, A., Silva, A., Silva, A., Silva, A., Silva, A., Silva, A., Silva, A., Silva, A., Silva, A., Silva, A., . . . Zappi, A. (2020). T. *PLoS ONE*, *3*, e123.",
			"SILVA, Ana *et al.* T. **PLoS ONE**, San Francisco, v. 3, e123, 2020.",
		},
	} {
		t.Run(name, func(t *testing.T) {
			ref := tc.ref.Normalize()
			if got := ref.APA(); got != tc.apa {
				t.Errorf("APA\n got %s\nwant %s", got, tc.apa)
			}
			if got := ref.ABNT(accessed); got != tc.abnt {
				t.Errorf("ABNT\n got %s\nwant %s", got, tc.abnt)
			}
		})
	}
}

func TestMissing(t *testing.T) {
	got := Reference{Type: "report", Authors: people("JBRJ", ""), Title: "Política", Year: "sem data"}.Normalize().Missing()
	if want := []string{"ano", "editora", "local de publicação"}; !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestSameTitle(t *testing.T) {
	const title = "Growing knowledge: an overview of Seed Plant diversity in Brazil"
	for other, want := range map[string]bool{
		"GROWING KNOWLEDGE — an overview of seed plant diversity in Brazil": true,
		"Growing knowledge": false, // curto demais para confirmar
		"Brazilian Flora 2020: innovation and collaboration": false,
		"": false,
	} {
		if got := SameTitle(title, other); got != want {
			t.Errorf("SameTitle(%q) = %v, want %v", other, got, want)
		}
	}
}

func TestCrossrefLookupAndMerge(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.EscapedPath() != "/works/10.1590%2Fabc" {
			http.NotFound(w, r)
			return
		}
		w.Write([]byte(`{"message":{"type":"journal-article","title":["A <i>Cattleya<\/i> &amp; allies"],"container-title":["RODRIGUÉSIA"],
			"author":[{"family":"Zappi","given":"Daniela"},{"name":"BFG"}],"page":"1-9","volume":"66","DOI":"10.1590/abc",
			"issued":{"date-parts":[[2016]]},"published-print":{"date-parts":[[2015,12]]}}}`))
	}))
	defer ts.Close()
	c := &Crossref{HTTPClient: ts.Client(), BaseURL: ts.URL}

	registered, err := c.Lookup(context.Background(), "10.1590/abc")
	if err != nil {
		t.Fatal(err)
	}
	doc := Reference{Type: "article", Title: "A Cattleya", Year: "2014", Container: "Rodriguésia", Place: "Rio de Janeiro", Authors: people("Errado", "X")}
	got := Merge(doc, registered).ABNT(accessed)
	want := "ZAPPI, Daniela; BFG. A Cattleya & allies. **Rodriguésia**, Rio de Janeiro, v. 66, p. 1-9, 2015. DOI: https://doi.org/10.1590/abc."
	if got != want {
		t.Errorf("\n got %s\nwant %s", got, want)
	}

	if _, err := c.Lookup(context.Background(), "10.1590/other"); !errors.Is(err, ErrNotRegistered) {
		t.Errorf("unknown DOI: err = %v", err)
	}
}
