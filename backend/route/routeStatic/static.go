package routeStatic

import "github.com/gin-gonic/gin"

func Route(routerGroup *gin.RouterGroup) {
	staticUploadRoute(routerGroup)
	staticWwwRootRoute(routerGroup)
}
