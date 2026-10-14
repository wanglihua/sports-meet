package middleware

import (
	"strings"

	"sport/config"

	"github.com/gin-gonic/gin"
)

func Cache() gin.HandlerFunc {

	return func(c *gin.Context) {
		var shouldCache = false

		if strings.HasPrefix(c.Request.URL.Path, config.StaticRouteUrl) {
			shouldCache = true
		}

		if strings.HasPrefix(c.Request.RequestURI, "/favicon.") {
			shouldCache = true
		}

		if strings.HasPrefix(c.Request.URL.Path, config.UploadRouteUrl) {
			shouldCache = true
		}

		if shouldCache {
			c.Header("Cache-Control", "public, max-age=31536000") // 缓存一年
		}

		c.Next()
	}
}
