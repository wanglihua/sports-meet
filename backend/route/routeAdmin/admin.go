package routeAdmin

import (
	"sport/route/routeAdmin/routeAuth"
	"sport/route/routeAdmin/routeCommon"
	"sport/route/routeAdmin/routeHome"
	"sport/route/routeAdmin/routeSportMeet"
	"sport/route/routeAdmin/routeSystem"

	"github.com/gin-gonic/gin"
)

func Route(routerGroup *gin.RouterGroup) {
	routeAuth.Route(routerGroup)
	routeCommon.Route(routerGroup)
	routeHome.Route(routerGroup)
	routeSportMeet.Route(routerGroup)
	routeSystem.Route(routerGroup)
}
