package system_route

import (
	"cube/route/admin_route/system_route/job_route"

	"github.com/gin-gonic/gin"
)

func Route(router *gin.RouterGroup) {
	job_route.Route(router)
}
