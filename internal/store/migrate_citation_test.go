package store

import (
	"path/filepath"
	"testing"
)

// TestOpen_AddsCitationColumnsToLegacyDB opens a database whose pdfs table
// predates the citation columns and checks that its rows survive and accept
// a citation.
func TestOpen_AddsCitationColumnsToLegacyDB(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pre.db")
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, stmt := range []string{
		`ALTER TABLE pdfs DROP COLUMN citation_apa`,
		`ALTER TABLE pdfs DROP COLUMN citation_abnt`,
		`INSERT INTO pdfs (id, name, storage_key, sha256, created_at) VALUES ('p1', 'Antigo', 'k', 'h', '2020-01-01T00:00:00Z')`,
	} {
		if _, err := db.Exec(stmt); err != nil {
			t.Fatal(err)
		}
	}
	db.Close()

	db, err = Open(path)
	if err != nil {
		t.Fatalf("reopen legacy db: %v", err)
	}
	defer db.Close()
	want := "LIMA. **Flora**."
	got, err := NewPDFStore(db, func() string { return "m" }).Update("p1", UpdateParams{CitationABNT: &want})
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "Antigo" || got.CitationABNT != want || got.CitationAPA != "" {
		t.Fatalf("unexpected row: %+v", got)
	}
}
