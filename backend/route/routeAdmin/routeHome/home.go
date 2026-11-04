package routeHome

import "github.com/gin-gonic/gin"

func Route(router *gin.RouterGroup) {
	homeDataRoute(router)
	homePasswordChangeSaveRoute(router)
	homePasswordChangeShowRoute(router)
	homeUploadFileRoute(router)
}
