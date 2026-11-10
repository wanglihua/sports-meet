package job_route

import "github.com/gin-gonic/gin"

func Route(router *gin.RouterGroup) {
	jobDataRoute(router)
	jobListRoute(router)
}
