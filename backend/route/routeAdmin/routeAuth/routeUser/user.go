package routeUser

import "github.com/gin-gonic/gin"

func Route(routerGroup *gin.RouterGroup) {
	userDeleteRoute(routerGroup)
	userDetailRoute(routerGroup)
	userListRoute(routerGroup)
	userSaveRoute(routerGroup)
}
