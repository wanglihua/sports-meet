package routeHome

import "github.com/gin-gonic/gin"

func Route(routerGroup *gin.RouterGroup) {
	homeDataRoute(routerGroup)
	homePasswordChangeSaveRoute(routerGroup)
	homePasswordChangeShowRoute(routerGroup)
	homeUploadFileRoute(routerGroup)
}
