package routeGroupMember

import "github.com/gin-gonic/gin"

func Route(router *gin.RouterGroup) {
	groupMemberAddRoute(router)
	groupMemberGroupListRoute(router)
	groupMemberRemoveRoute(router)
	groupMemberUserListRoute(router)

}
