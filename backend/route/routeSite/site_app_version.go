package routeSite

import (
	"net/http"

	"sport/config"
	"sport/core"

	"github.com/gin-gonic/gin"
)

type SiteAppVersionActionResult struct {
	core.ResultMessage
	Version string `json:"version"`
}

func siteAppVersion(routerGroup *gin.RouterGroup) {
	type ActionResult = SiteAppVersionActionResult

	routerGroup.POST("version", func(c *gin.Context) {
		var version = config.AppVersion

		c.JSON(http.StatusOK, ActionResult{
			Success: true,
			Message: "success",
			Version: version,
		})
	})
}
