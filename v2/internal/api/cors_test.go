package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestCORS(t *testing.T) {
	gin.SetMode(gin.TestMode)
	app := &App{} // Minimum App for SetupRouter
	router := SetupRouter(app)

	t.Run("OPTIONS preflight", func(t *testing.T) {
		req, _ := http.NewRequest("OPTIONS", "/upload", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusNoContent {
			t.Errorf("Expected status 204 for OPTIONS, got %d", w.Code)
		}

		headers := w.Header()
		if headers.Get("Access-Control-Allow-Origin") != "*" {
			t.Errorf("Expected Access-Control-Allow-Origin: *, got %s", headers.Get("Access-Control-Allow-Origin"))
		}
		if headers.Get("Access-Control-Allow-Methods") == "" {
			t.Error("Expected Access-Control-Allow-Methods header to be set")
		}
	})

	t.Run("POST request CORS headers", func(t *testing.T) {
		// Note: This will likely fail the handler logic (missing file), but we check CORS headers
		req, _ := http.NewRequest("POST", "/upload", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Header().Get("Access-Control-Allow-Origin") != "*" {
			t.Errorf("Expected Access-Control-Allow-Origin: *, got %s", w.Header().Get("Access-Control-Allow-Origin"))
		}
	})
}
