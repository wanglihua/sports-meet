package routeAdmin

import (
	"cube/route/routeAdmin/routeAuth"
	"cube/route/routeAdmin/routeCommon"
	"cube/route/routeAdmin/routeHome"
	"cube/route/routeAdmin/routeSport"
	"cube/route/routeAdmin/routeSystem"

	"github.com/gin-gonic/gin"
)

func Route(router *gin.RouterGroup) {
	routeAuth.Route(router)
	routeCommon.Route(router)
	routeHome.Route(router)
	routeSport.Route(router)
	routeSystem.Route(router)
}
