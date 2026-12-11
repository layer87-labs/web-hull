package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestCacheMiddleware_ImmutableOnlyWhenHashed(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(CacheMiddleware(time.Hour, 365*24*time.Hour))
	r.GET("/*any", func(c *gin.Context) { c.String(http.StatusOK, "ok") })

	cases := map[string]string{
		"/static/css/style.css?v=abc123": "public, max-age=31536000, immutable",
		"/static/js/menu.js?v=abc123":    "public, max-age=31536000, immutable",
		"/static/css/style.css":          "no-cache",
		"/static/js/menu.js":             "no-cache",
		"/":                              "no-cache",
	}
	for url, want := range cases {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, url, nil))
		if got := w.Header().Get("Cache-Control"); got != want {
			t.Errorf("%s: Cache-Control = %q, want %q", url, got, want)
		}
	}
}
