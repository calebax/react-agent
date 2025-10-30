package handlers_test

import (
    "net/http"
    "net/http/httptest"
    "testing"

    "react-xlsx/internal/server"
)

func TestHealth(t *testing.T) {
    r := server.NewRouter()

    req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
    w := httptest.NewRecorder()
    r.ServeHTTP(w, req)

    if w.Code != http.StatusOK {
        t.Fatalf("expected status 200, got %d", w.Code)
    }
}