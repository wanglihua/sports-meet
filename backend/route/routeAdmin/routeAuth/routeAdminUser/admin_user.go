package routeAdminUser

import "github.com/gin-gonic/gin"

func Route(routerGroup *gin.RouterGroup) {
	adminUserAddRoute(routerGroup)
	adminUserListRoute(routerGroup)
	adminUserRemoveRoute(routerGroup)
}
