package routeCommon

import "github.com/gin-gonic/gin"

func Route(routerGroup *gin.RouterGroup) {
	commonLayoutRoute(routerGroup)
	commonLoginRoute(routerGroup)
	commonLogoutRoute(routerGroup)
}
