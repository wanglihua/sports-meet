package routeSystem

import (
	"sport/route/routeAdmin/routeSystem/routeJob"

	"github.com/gin-gonic/gin"
)

func Route(routerGroup *gin.RouterGroup) {
	routeJob.Route(routerGroup)
}
