package routeUserLoginLog

import "github.com/gin-gonic/gin"

func Route(router *gin.RouterGroup) {
	userLoginLogListRoute(router)
}
