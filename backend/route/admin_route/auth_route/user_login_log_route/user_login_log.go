package user_login_log_route

import "github.com/gin-gonic/gin"

func Route(router *gin.RouterGroup) {
	userLoginLogListRoute(router)
}
