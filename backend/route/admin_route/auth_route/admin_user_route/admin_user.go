package admin_user_route

import "github.com/gin-gonic/gin"

func Route(router *gin.RouterGroup) {
	adminUserAddRoute(router)
	adminUserListRoute(router)
	adminUserRemoveRoute(router)
}
