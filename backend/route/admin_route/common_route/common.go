package common_route

import "github.com/gin-gonic/gin"

func Route(router *gin.RouterGroup) {
	commonLayoutRoute(router)
	commonLoginRoute(router)
	commonLogoTitleRoute(router)
	commonLogoutRoute(router)
}
