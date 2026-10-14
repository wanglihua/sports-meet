package routeWarehouse

import "github.com/gin-gonic/gin"

func Route(routerGroup *gin.RouterGroup) {
	warehouseDeleteRoute(routerGroup)
	warehouseDetailRoute(routerGroup)
	warehouseListRoute(routerGroup)
	warehouseSaveRoute(routerGroup)
}
