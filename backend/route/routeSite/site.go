package routeSite

import (
	"github.com/gin-gonic/gin"
)

func Route(router *gin.RouterGroup) {
	siteAppVersion(router)
	siteCaptchaCreateRoute(router)
	siteCaptchaVerifyRoute(router)
	sitePingRoute(router)
	siteWebsocketRoute(router)
}
