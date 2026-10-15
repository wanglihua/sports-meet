package routeSportEventScore

import (
	"sport/core"
	"sport/domain/passRes"
	"sport/route/action"

	"github.com/gin-gonic/gin"
)

type SportEventScoreExportActionParam struct {
}

func (p *SportEventScoreExportActionParam) Validate() error {
	return nil
}

type SportEventScoreExportActionResult struct {
	core.ResultMessage
}

func sportEventScoreExportRoute(routerGroup *gin.RouterGroup) {
	type ActionParam = SportEventScoreExportActionParam
	type ActionResult = SportEventScoreExportActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     passRes.AdminOnly,
	}

	routerGroup.POST("sport_event_score_export", action.Handle(actionConfig, func(c *gin.Context) error {
		return nil
	}))
}
