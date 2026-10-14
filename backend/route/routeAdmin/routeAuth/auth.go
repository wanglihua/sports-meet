package routeAuth

import (
	"sport/route/routeAdmin/routeAuth/routeAdminUser"
	"sport/route/routeAdmin/routeAuth/routeGroup"
	"sport/route/routeAdmin/routeAuth/routeGroupMember"
	"sport/route/routeAdmin/routeAuth/routeGroupPassRes"
	"sport/route/routeAdmin/routeAuth/routePassRes"
	"sport/route/routeAdmin/routeAuth/routeUser"
	"sport/route/routeAdmin/routeAuth/routeUserLoginLog"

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
