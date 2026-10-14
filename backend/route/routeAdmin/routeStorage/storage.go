package routeStorage

import (
	"sport/route/routeAdmin/routeStorage/routeWarehouse"

	"github.com/gin-gonic/gin"
)

func Route(routerGroup *gin.RouterGroup) {
	routeWarehouse.Route(routerGroup)
}
