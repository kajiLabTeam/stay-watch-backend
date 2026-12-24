package docs

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestServesPageAndSpec(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	Register(r)
	for path, want := range map[string]string{
		"/docs":              "swagger-ui",
		"/docs/openapi.yaml": "/admin/closed-days",
	} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), want) {
			t.Errorf("GET %s: %d, body has %q: %v", path, w.Code, want, strings.Contains(w.Body.String(), want))
		}
	}
}
