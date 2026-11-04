package routeSystem

import (
	"cube/route/routeAdmin/routeSystem/routeJob"

	"github.com/gin-gonic/gin"
)

func Route(router *gin.RouterGroup) {
	routeJob.Route(router)
}
