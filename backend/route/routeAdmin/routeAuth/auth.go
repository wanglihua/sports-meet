package routeAuth

import (
	"cube/route/routeAdmin/routeAuth/routeAdminUser"
	"cube/route/routeAdmin/routeAuth/routeGroup"
	"cube/route/routeAdmin/routeAuth/routeGroupMember"
	"cube/route/routeAdmin/routeAuth/routeGroupPassRes"
	"cube/route/routeAdmin/routeAuth/routePassRes"
	"cube/route/routeAdmin/routeAuth/routeUser"
	"cube/route/routeAdmin/routeAuth/routeUserLoginLog"

	"github.com/gin-gonic/gin"
)

func Route(routerGroup *gin.RouterGroup) {
	routeAdminUser.Route(routerGroup)
	routeGroup.Route(routerGroup)
	routeGroupMember.Route(routerGroup)
	routeGroupPassRes.Route(routerGroup)
	routePassRes.Route(routerGroup)
	routeUser.Route(routerGroup)
	routeUserLoginLog.Route(routerGroup)
}
