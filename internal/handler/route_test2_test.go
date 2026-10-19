package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestRouteCompare(t *testing.T) {
	engine := NewRouter().Setup()
	engine.GET("/api/v1/app-info", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"code": 0, "marker": "app-info-hit"})
	})
	for _, p := range []string{"/api/v1/health", "/api/v1/app-info", "/api/v1/app-info-x"} {
		w := httptest.NewRecorder()
		engine.ServeHTTP(w, httptest.NewRequest("GET", p, nil))
		t.Logf("%s -> %d %s", p, w.Code, w.Body.String())
	}
}
