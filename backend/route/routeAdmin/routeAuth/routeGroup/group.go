package routeGroup

import "github.com/gin-gonic/gin"

func Route(routerGroup *gin.RouterGroup) {
	groupDeleteRoute(routerGroup)
	groupDetailRoute(routerGroup)
	groupListRoute(routerGroup)
	groupSaveRoute(routerGroup)
}
