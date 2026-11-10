package route

import (
	"cube/middleware"
	"cube/route/admin_route"
	"cube/route/site_route"
	"cube/route/static_route"
	"cube/server"

	"github.com/gin-gonic/gin"
)

func Route(engine *gin.Engine) {
	admin_route.Route(server.CreateGinAdminGroup(engine))
	site_route.Route(server.CreateGinSiteGroup(engine))

	var staticGroup = server.CreateGinStaticGroup(engine)
	staticGroup.Use(middleware.Cache())
	static_route.Route(staticGroup)
}
