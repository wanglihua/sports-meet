package routeSport

import (
	"cube/route/routeAdmin/routeSport/routeSportEvent"
	"cube/route/routeAdmin/routeSport/routeSportEventScore"
	"cube/route/routeAdmin/routeSport/routeSportMeet"
	"cube/route/routeAdmin/routeSport/routeSportMeetAthlete"

	"github.com/gin-gonic/gin"
)

func Route(routerGroup *gin.RouterGroup) {
	routeSportEvent.Route(routerGroup)
	routeSportEventScore.Route(routerGroup)
	routeSportMeet.Route(routerGroup)
	routeSportMeetAthlete.Route(routerGroup)
}
