package routeUserLoginLog

import "github.com/gin-gonic/gin"

func Route(routerGroup *gin.RouterGroup) {
	userLoginLogListRoute(routerGroup)
}
