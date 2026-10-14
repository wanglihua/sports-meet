package routeGroupMember

import "github.com/gin-gonic/gin"

func Route(routerGroup *gin.RouterGroup) {
	groupMemberAddRoute(routerGroup)
	groupMemberGroupListRoute(routerGroup)
	groupMemberRemoveRoute(routerGroup)
	groupMemberUserListRoute(routerGroup)

}
