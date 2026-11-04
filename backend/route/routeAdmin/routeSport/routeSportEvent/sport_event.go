package routeSportEvent

import "github.com/gin-gonic/gin"

func Route(router *gin.RouterGroup) {
	sportEventDeleteRoute(router)
	sportEventDetailRoute(router)
	sportEventListRoute(router)
	sportEventSaveRoute(router)
}
