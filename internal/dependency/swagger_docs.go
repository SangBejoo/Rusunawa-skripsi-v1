package dependency

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"
)

// RegisterSwaggerDocsRoutes exposes a self-hosted Scalar API reference
// backed by the generated grpc-gateway swagger JSON.
//
// Paths are obscured with a random token so they are not guessable by
// scanners (this is obscurity, not access control). If token is empty
// the routes are not registered at all.
func RegisterSwaggerDocsRoutes(httpMux *http.ServeMux, specPath, token, serviceName string) {
	if token == "" {
		slog.Info("swagger docs disabled (SWAGGER_DOCS_TOKEN not set)")
		return
	}
	spec, err := os.ReadFile(specPath)
	if err != nil {
		slog.Error(fmt.Sprintf("swagger docs: cannot read spec %s: %v", specPath, err))
		return
	}
	base := "/docs-" + token + "/" + serviceName

	httpMux.HandleFunc(base+"/openapi.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(spec)
	})
	httpMux.HandleFunc(base+"/reference", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		html := `<!doctype html>
<html>
<body>
  <script id="api-reference" data-url="` + base + `/openapi.json"></script>
  <script src="https://cdn.jsdelivr.net/npm/@scalar/api-reference"></script>
</body>
</html>`
		_, _ = w.Write([]byte(html))
	})
	slog.Info(fmt.Sprintf("swagger docs enabled at %s/reference", base))
}
