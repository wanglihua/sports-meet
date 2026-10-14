package routeSport

import (
	"sport/route/routeAdmin/routeSport/routeSportMeet"
	"sport/route/routeAdmin/routeSport/routeSportMeetAthlete"

	"github.com/gin-gonic/gin"
)

func Route(routerGroup *gin.RouterGroup) {
	routeSportMeet.Route(routerGroup)
	routeSportMeetAthlete.Route(routerGroup)
}
