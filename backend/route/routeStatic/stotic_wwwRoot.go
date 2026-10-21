package routeStatic

import (
	"embed"
	"fmt"
	"io/fs"
	"net/http"

	"sport/config"
	"sport/core"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

/*

Pattern Matching Rules
The embed directive supports several pattern types:

file.txt - exact file match
dir/* - all entries directly in a directory; if a matched entry is a directory, its non-hidden subtree is embedded
dir/** - not supported; use dir instead
dir - the directory and all contents recursively

*/

//go:embed wwwRoot
var wwwRootFs embed.FS

func staticWwwRootRoute(routerGroup *gin.RouterGroup) {
	staticFs, err := fs.Sub(wwwRootFs, "wwwRoot/static")
	if err != nil {
		fmt.Println(fmt.Sprint(err))
		logrus.Fatal(err)
	}

	routerGroup.StaticFS(config.StaticRouteUrl, http.FS(staticFs))

	routerGroup.GET("/favicon.webp", func(c *gin.Context) {
		core.ErrorHandle(c, func() error {
			fileContent, err := wwwRootFs.ReadFile("wwwRoot/favicon.webp")
			if err != nil {
				logrus.Error(err)
				return err
			}

			c.Data(http.StatusOK, "image/webp", fileContent)

			return nil
		})
	})

	/*
		HTTP redirects
		Use c.Redirect with an appropriate HTTP status code to redirect the client:

		301 (http.StatusMovedPermanently)  — the resource has permanently moved. Browsers and search engines update their caches.
		302 (http.StatusFound)             — temporary redirect. The browser follows but does not cache the new URL.
		307 (http.StatusTemporaryRedirect) — like 302, but the browser must preserve the original HTTP method (useful for POST redirects).
		308 (http.StatusPermanentRedirect) — like 301, but the browser must preserve the original HTTP method.
	*/

	routerGroup.GET("/", func(c *gin.Context) {
		core.ErrorHandle(c, func() error {
			c.Redirect(http.StatusFound, "/admin")
			return nil
		})
	})

	var indexHtmlRoute = func(c *gin.Context) {
		core.ErrorHandle(c, func() error {
			file, err := wwwRootFs.ReadFile("wwwRoot/index.html")
			if err != nil {
				logrus.Error(err)
				return err
			}

			// 这个 index.html 不缓存
			c.Header("Cache-Control", "public, max-age=0")
			c.Data(http.StatusOK, "text/html", file)

			return nil
		})
	}

	routerGroup.GET("/admin", func(c *gin.Context) {
		indexHtmlRoute(c)
	})

	routerGroup.GET("/admin/*any", func(c *gin.Context) {
		indexHtmlRoute(c)
	})
}
