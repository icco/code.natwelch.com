package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestEnvOr(t *testing.T) {
	const key = "CODE_TEST_ENVOR"
	os.Unsetenv(key)
	if got := envOr(key, "fallback"); got != "fallback" {
		t.Errorf("envOr(unset) = %q, want fallback", got)
	}
	os.Setenv(key, "value")
	defer os.Unsetenv(key)
	if got := envOr(key, "fallback"); got != "value" {
		t.Errorf("envOr(set) = %q, want value", got)
	}
}

func TestWriteCSV(t *testing.T) {
	rec := httptest.NewRecorder()
	writeCSV(rec, "date", map[string]int64{"2024-03-02": 1, "2024-03-01": 5})

	want := "date,count\n2024-03-01,5\n2024-03-02,1\n"
	if got := rec.Body.String(); got != want {
		t.Errorf("writeCSV body = %q, want %q", got, want)
	}
	if ct := rec.Header().Get("content-type"); !strings.HasPrefix(ct, "text/csv") {
		t.Errorf("content-type = %q, want text/csv", ct)
	}
}

// TestContentSecurityPolicy asserts every route sends the CSP and no HSTS.
func TestContentSecurityPolicy(t *testing.T) {
	const want = "default-src 'none'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self'; connect-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"
	h := router(nil, "")
	for _, path := range []string{"/", "/app.js", "/favicon.ico", "/healthz"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "https://code.example.com"+path, nil))
		if rec.Code != http.StatusOK {
			t.Errorf("%s: status = %d, want 200", path, rec.Code)
		}
		if got := rec.Header().Get("Content-Security-Policy"); got != want {
			t.Errorf("%s: Content-Security-Policy = %q, want %q", path, got, want)
		}
		if got := rec.Header().Get("Strict-Transport-Security"); got != "" {
			t.Errorf("%s: Strict-Transport-Security = %q, want empty", path, got)
		}
	}
}
