package routeSportEventScore

import (
	"sport/core"
	"sport/domain/passRes"
	"sport/route/action"

	"github.com/gin-gonic/gin"
)

type SportEventScoreImportTemplateActionParam struct {
}

func (p *SportEventScoreImportTemplateActionParam) Validate() error {
	return nil
}

type SportEventScoreImportTemplateActionResult struct {
	core.ResultMessage
}

func sportEventScoreImportTemplateRoute(routerGroup *gin.RouterGroup) {
	type ActionParam = SportEventScoreImportTemplateActionParam
	type ActionResult = SportEventScoreImportTemplateActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     passRes.AdminOnly,
	}

	routerGroup.POST("sport_event_score_import_template", action.Handle(actionConfig, func(c *gin.Context) error {
		return nil
	}))
}
