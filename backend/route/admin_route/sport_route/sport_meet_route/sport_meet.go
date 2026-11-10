package sport_meet_route

import "github.com/gin-gonic/gin"

func Route(router *gin.RouterGroup) {
	sportMeetDeleteRoute(router)
	sportMeetDetailRoute(router)
	sportMeetListRoute(router)
	sportMeetSaveRoute(router)
	sportMeetSetCurrentRoute(router)
}
