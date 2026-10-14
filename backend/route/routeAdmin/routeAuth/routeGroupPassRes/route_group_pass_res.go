package routeGroupPassRes

import "github.com/gin-gonic/gin"

func Route(routerGroup *gin.RouterGroup) {
	groupPassResAddRoute(routerGroup)
	groupPassResGroupListRoute(routerGroup)
	groupPassResPassResListRoute(routerGroup)
	groupPassResRemoveRoute(routerGroup)
}
