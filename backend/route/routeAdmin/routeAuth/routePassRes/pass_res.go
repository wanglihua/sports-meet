package routePassRes

import "github.com/gin-gonic/gin"

func Route(routerGroup *gin.RouterGroup) {
	passResInitDataRoute(routerGroup)
	passResListRoute(routerGroup)
}
