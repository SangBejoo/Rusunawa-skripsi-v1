package dependency

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRegisterSwaggerDocsRoutes(t *testing.T) {
	dir := t.TempDir()
	specPath := filepath.Join(dir, "api.swagger.json")
	spec := []byte(`{"swagger":"2.0","paths":{}}`)
	if err := os.WriteFile(specPath, spec, 0o600); err != nil {
		t.Fatal(err)
	}

	mux := http.NewServeMux()
	RegisterSwaggerDocsRoutes(mux, specPath, "tok123", "svc")

	// Spec route serves the file bytes as JSON.
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/docs-tok123/svc/openapi.json", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("openapi.json status = %d", rec.Code)
	}
	if rec.Body.String() != string(spec) {
		t.Fatalf("openapi.json body = %q", rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("openapi.json content-type = %q", ct)
	}

	// Reference route serves the Scalar embed pointing at the spec URL.
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/docs-tok123/svc/reference", nil))
	body := rec.Body.String()
	if rec.Code != http.StatusOK {
		t.Fatalf("reference status = %d", rec.Code)
	}
	if want := `data-url="/docs-tok123/svc/openapi.json"`; !strings.Contains(body, want) {
		t.Fatalf("reference missing %s, got %q", want, body)
	}
	if !strings.Contains(body, "@scalar/api-reference") {
		t.Fatalf("reference missing scalar CDN script, got %q", body)
	}

	// Unobscured paths must not resolve.
	for _, p := range []string{"/docs/svc/openapi.json", "/swagger", "/docs/svc/reference"} {
		rec = httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, p, nil))
		if rec.Code != http.StatusNotFound {
			t.Fatalf("%s status = %d, want 404", p, rec.Code)
		}
	}
}

func TestRegisterSwaggerDocsRoutesDisabledWithoutToken(t *testing.T) {
	mux := http.NewServeMux()
	RegisterSwaggerDocsRoutes(mux, filepath.Join(t.TempDir(), "missing.json"), "", "svc")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/docs-/svc/openapi.json", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404 when token empty", rec.Code)
	}
}
