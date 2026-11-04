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

func Route(router *gin.RouterGroup) {
	routeAdminUser.Route(router)
	routeGroup.Route(router)
	routeGroupMember.Route(router)
	routeGroupPassRes.Route(router)
	routePassRes.Route(router)
	routeUser.Route(router)
	routeUserLoginLog.Route(router)
}
