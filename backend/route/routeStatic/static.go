package routeStatic

import "github.com/gin-gonic/gin"

func Route(router *gin.RouterGroup) {
	staticUploadRoute(router)
	staticWwwRootRoute(router)
}
