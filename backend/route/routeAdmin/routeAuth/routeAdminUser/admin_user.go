package routeAdminUser

import "github.com/gin-gonic/gin"

func Route(router *gin.RouterGroup) {
	adminUserAddRoute(router)
	adminUserListRoute(router)
	adminUserRemoveRoute(router)
}
