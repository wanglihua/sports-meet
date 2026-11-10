package group_route

import "github.com/gin-gonic/gin"

func Route(router *gin.RouterGroup) {
	groupDeleteRoute(router)
	groupDetailRoute(router)
	groupListRoute(router)
	groupSaveRoute(router)
}
