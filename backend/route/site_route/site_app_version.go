package site_route

import (
	"net/http"

	"cube/config"
	"cube/core"

	"github.com/gin-gonic/gin"
)

type SiteAppVersionActionResult struct {
	core.ResultMessage
	Version string `json:"version"`
}

func siteAppVersion(router *gin.RouterGroup) {
	type ActionResult = SiteAppVersionActionResult

	router.POST("version", func(c *gin.Context) {
		var version = config.AppVersion()

		c.JSON(http.StatusOK, ActionResult{
			Success: true,
			Message: "success",
			Version: version,
		})
	})
}
