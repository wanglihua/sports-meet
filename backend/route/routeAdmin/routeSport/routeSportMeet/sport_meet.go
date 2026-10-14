package routeSportMeet

import "github.com/gin-gonic/gin"

func Route(routerGroup *gin.RouterGroup) {
	sportMeetDeleteRoute(routerGroup)
	sportMeetDetailRoute(routerGroup)
	sportMeetListRoute(routerGroup)
	sportMeetSaveRoute(routerGroup)
	sportMeetSetCurrentRoute(routerGroup)
}
