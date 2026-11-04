package routeSportMeetAthlete

import "github.com/gin-gonic/gin"

func Route(router *gin.RouterGroup) {
	sportMeetAthleteDeleteRoute(router)
	sportMeetAthleteDetailRoute(router)
	sportMeetAthleteListRoute(router)
	sportMeetAthleteSaveRoute(router)
}
