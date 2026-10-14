package routeJob

import "github.com/gin-gonic/gin"

func Route(routerGroup *gin.RouterGroup) {
	jobDataRoute(routerGroup)
	jobListRoute(routerGroup)
}
