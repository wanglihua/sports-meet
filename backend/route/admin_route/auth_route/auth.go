package auth_route

import (
	"cube/route/admin_route/auth_route/admin_user_route"
	"cube/route/admin_route/auth_route/user_login_log_route"
	"cube/route/admin_route/auth_route/user_route"

	"github.com/gin-gonic/gin"
)

func Route(router *gin.RouterGroup) {
	admin_user_route.Route(router)
	user_route.Route(router)
	user_login_log_route.Route(router)
}
