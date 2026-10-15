package routeSportEventScore

import (
	"sport/core"
	"sport/domain/passRes"
	"sport/route/action"

	"github.com/gin-gonic/gin"
)

type SportEventScoreImportActionParam struct {
}

func (p *SportEventScoreImportActionParam) Validate() error {
	return nil
}

type SportEventScoreImportActionResult struct {
	core.ResultMessage
}

func sportEventScoreImportRoute(routerGroup *gin.RouterGroup) {
	type ActionParam = SportEventScoreImportActionParam
	type ActionResult = SportEventScoreImportActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     passRes.AdminOnly,
	}

	routerGroup.POST("sport_event_score_import", action.Handle(actionConfig, func(c *gin.Context) error {
		return nil
	}))
}
