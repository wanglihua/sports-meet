package routeSport

import (
	"sport/route/routeAdmin/routeSport/routeSportEvent"
	"sport/route/routeAdmin/routeSport/routeSportEventScore"
	"sport/route/routeAdmin/routeSport/routeSportMeet"
	"sport/route/routeAdmin/routeSport/routeSportMeetAthlete"

	"github.com/gin-gonic/gin"
)

func Route(routerGroup *gin.RouterGroup) {
	routeSportEvent.Route(routerGroup)
	routeSportEventScore.Route(routerGroup)
	routeSportMeet.Route(routerGroup)
	routeSportMeetAthlete.Route(routerGroup)
}
