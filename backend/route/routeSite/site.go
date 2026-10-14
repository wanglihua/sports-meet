package routeSite

import (
	"github.com/gin-gonic/gin"
)

func Route(routerGroup *gin.RouterGroup) {
	siteAppVersion(routerGroup)
	siteCaptchaCreateRoute(routerGroup)
	siteCaptchaVerifyRoute(routerGroup)
	sitePingRoute(routerGroup)
	siteWebsocketRoute(routerGroup)
}
