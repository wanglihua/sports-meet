package sport_route

import (
	"cube/route/admin_route/sport_route/sport_event_route"
	"cube/route/admin_route/sport_route/sport_event_score_route"
	"cube/route/admin_route/sport_route/sport_meet_athlete_route"
	"cube/route/admin_route/sport_route/sport_meet_route"

	"github.com/gin-gonic/gin"
)

func Route(router *gin.RouterGroup) {
	sport_event_route.Route(router)
	sport_event_score_route.Route(router)
	sport_meet_route.Route(router)
	sport_meet_athlete_route.Route(router)
}
