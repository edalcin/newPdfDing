package store

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

// Only Gemini 4 text models are offered, with the default first.
func TestListModelsOffersOnlyGemini4(t *testing.T) {
	const catalogue = `{"models":[
	{"name":"models/gemini-3.8-flash","supportedGenerationMethods":["generateContent"]},
	{"name":"models/gemini-4-carbon","supportedGenerationMethods":["generateContent"]},
	{"name":"models/gemini-4-argon","supportedGenerationMethods":["generateContent"]},
	{"name":"models/gemini-4-helium","supportedGenerationMethods":["generateContent"]},
	{"name":"models/gemini-4-live","supportedGenerationMethods":["generateContent"]},
	{"name":"models/gemini-4-neon","supportedGenerationMethods":["bidiGenerateContent"]},
	{"name":"models/gemini-40-carbon","supportedGenerationMethods":["generateContent"]},
	{"name":"models/gemini-helium","supportedGenerationMethods":["generateContent"]}
	]}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(catalogue))
	}))
	defer srv.Close()

	c := NewGeminiClient("key")
	c.BaseURL = srv.URL
	models, err := c.ListModels(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, m := range models {
		got = append(got, m.Name)
	}
	if want := []string{"models/gemini-helium", "models/gemini-4-carbon"}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
