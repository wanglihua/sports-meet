package admin_route

import (
	"cube/route/admin_route/auth_route"
	"cube/route/admin_route/common_route"
	"cube/route/admin_route/home_route"
	"cube/route/admin_route/sport_route"
	"cube/route/admin_route/system_route"

	"github.com/gin-gonic/gin"
)

func Route(router *gin.RouterGroup) {
	auth_route.Route(router)
	common_route.Route(router)
	home_route.Route(router)
	sport_route.Route(router)
	system_route.Route(router)
}
