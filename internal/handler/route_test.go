package handler

import (
	"net/http"
	"net/http/httptest"

	"github.com/gin-gonic/gin"
	"testing"
)

// 复现：Setup 后追加注册 app-info 是否可达
func TestAppInfoRouteAfterSetup(t *testing.T) {
	engine := NewRouter().Setup()
	engine.GET("/api/v1/app-info", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"code": 0})
	})
	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/api/v1/app-info", nil)
	engine.ServeHTTP(w, req)
	t.Logf("status=%d body=%s", w.Code, w.Body.String())
	if w.Code != 200 {
		t.Fatalf("app-info 路由不可达: %d", w.Code)
	}
}
