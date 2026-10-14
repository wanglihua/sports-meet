package route

import (
	"sport/middleware"
	"sport/route/routeAdmin"
	"sport/route/routeSite"
	"sport/route/routeStatic"
	"sport/server"

	"github.com/gin-gonic/gin"
)

func Route(engine *gin.Engine) {
	routeAdmin.Route(server.CreateGinAdminGroup(engine))
	routeSite.Route(server.CreateGinSiteGroup(engine))

	var staticGroup = server.CreateGinStaticGroup(engine)
	staticGroup.Use(middleware.Cache())
	routeStatic.Route(staticGroup)
}
