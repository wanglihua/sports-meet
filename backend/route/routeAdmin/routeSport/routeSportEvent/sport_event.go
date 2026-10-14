package routeSportEvent

import "github.com/gin-gonic/gin"

func Route(routerGroup *gin.RouterGroup) {
	sportEventDeleteRoute(routerGroup)
	sportEventDetailRoute(routerGroup)
	sportEventListRoute(routerGroup)
	sportEventSaveRoute(routerGroup)
}
