package main

import (
	"fss/internal/service"
	transport "fss/internal/transport/http"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSafeName(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{`C:\fake\report.pdf`, "report.pdf"},
		{"../secret.txt", "secret.txt"},
		{" \u0000 ", "file"},
	} {
		if got := service.SafeName(tc.input); got != tc.want {
			t.Errorf("SafeName(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}

func TestDownloadInvalidID(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/files/nope/download", nil)
	rec := httptest.NewRecorder()
	transport.New(nil, nil).ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "Invalid file ID") {
		t.Fatalf("unexpected response: %d %s", rec.Code, rec.Body.String())
	}
}
