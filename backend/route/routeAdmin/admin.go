package routeAdmin

import (
	"cube/route/routeAdmin/routeAuth"
	"cube/route/routeAdmin/routeCommon"
	"cube/route/routeAdmin/routeHome"
	"cube/route/routeAdmin/routeSport"
	"cube/route/routeAdmin/routeSystem"

	"github.com/gin-gonic/gin"
)

func Route(routerGroup *gin.RouterGroup) {
	routeAuth.Route(routerGroup)
	routeCommon.Route(routerGroup)
	routeHome.Route(routerGroup)
	routeSport.Route(routerGroup)
	routeSystem.Route(routerGroup)
}
