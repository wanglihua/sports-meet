package route

import (
	"cube/middleware"
	"cube/route/routeAdmin"
	"cube/route/routeSite"
	"cube/route/routeStatic"
	"cube/server"

	"github.com/gin-gonic/gin"
)

func Route(engine *gin.Engine) {
	routeAdmin.Route(server.CreateGinAdminGroup(engine))
	routeSite.Route(server.CreateGinSiteGroup(engine))

	var staticGroup = server.CreateGinStaticGroup(engine)
	staticGroup.Use(middleware.Cache())
	routeStatic.Route(staticGroup)
}
