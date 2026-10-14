package routeSportMeetAthlete

import "github.com/gin-gonic/gin"

func Route(routerGroup *gin.RouterGroup) {
	sportMeetAthleteDeleteRoute(routerGroup)
	sportMeetAthleteDetailRoute(routerGroup)
	sportMeetAthleteListRoute(routerGroup)
	sportMeetAthleteSaveRoute(routerGroup)
}
