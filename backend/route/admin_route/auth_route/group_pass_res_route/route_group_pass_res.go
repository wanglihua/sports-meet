package group_pass_res_route

import "github.com/gin-gonic/gin"

func Route(router *gin.RouterGroup) {
	groupPassResAddRoute(router)
	groupPassResGroupListRoute(router)
	groupPassResPassResListRoute(router)
	groupPassResRemoveRoute(router)
}
