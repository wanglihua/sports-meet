package routeUser

import "github.com/gin-gonic/gin"

func Route(router *gin.RouterGroup) {
	userDeleteRoute(router)
	userDetailRoute(router)
	userListRoute(router)
	userSaveRoute(router)
}
