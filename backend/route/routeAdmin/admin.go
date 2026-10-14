package routeAdmin

import (
	"sport/route/routeAdmin/routeAuth"
	"sport/route/routeAdmin/routeCommon"
	"sport/route/routeAdmin/routeHome"
	"sport/route/routeAdmin/routeStorage"
	"sport/route/routeAdmin/routeSystem"

	"github.com/gin-gonic/gin"
)

func Route(routerGroup *gin.RouterGroup) {
	routeAuth.Route(routerGroup)
	routeCommon.Route(routerGroup)
	routeHome.Route(routerGroup)
	routeStorage.Route(routerGroup)
	routeSystem.Route(routerGroup)
}
