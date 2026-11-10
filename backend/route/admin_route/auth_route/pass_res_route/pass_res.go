package pass_res_route

import "github.com/gin-gonic/gin"

func Route(router *gin.RouterGroup) {
	passResInitDataRoute(router)
	passResListRoute(router)
}
