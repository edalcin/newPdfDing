package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// TestHealthzReleasesConnection guards against /healthz holding on to the
// database connection: the pool has a single one, so a leak there freezes
// every later request that touches the database.
func TestHealthzReleasesConnection(t *testing.T) {
	srv, _ := testServer(t, false)
	handler := srv.Handler()

	for i := 1; i <= 2; i++ {
		rec := httptest.NewRecorder()
		done := make(chan struct{})
		go func() {
			defer close(done)
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
		}()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Fatalf("GET /healthz #%d blocked: database connection was not released", i)
		}
		if rec.Code != http.StatusOK || rec.Body.String() != "ok" {
			t.Fatalf("GET /healthz #%d: got %d %q, want 200 \"ok\"", i, rec.Code, rec.Body.String())
		}
	}
}
