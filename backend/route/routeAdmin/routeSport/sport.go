package routeSport

import (
	"cube/route/routeAdmin/routeSport/routeSportEvent"
	"cube/route/routeAdmin/routeSport/routeSportEventScore"
	"cube/route/routeAdmin/routeSport/routeSportMeet"
	"cube/route/routeAdmin/routeSport/routeSportMeetAthlete"

	"github.com/gin-gonic/gin"
)

func Route(router *gin.RouterGroup) {
	routeSportEvent.Route(router)
	routeSportEventScore.Route(router)
	routeSportMeet.Route(router)
	routeSportMeetAthlete.Route(router)
}
