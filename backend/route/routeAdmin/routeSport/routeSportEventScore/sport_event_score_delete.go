package routeSportEventScore

import (
	"fmt"
	"net/http"

	"sport/core"
	"sport/domain/domainSport"
	"sport/domain/passRes"
	"sport/route/action"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/sirupsen/logrus"
)

type SportEventScoreDeleteActionParam struct {
	IdList []int64 `json:"idList"`
}

func (p *SportEventScoreDeleteActionParam) Validate() error {
	if len(p.IdList) == 0 {
		return fmt.Errorf("请选择要删除的比赛得分")
	}
	return nil
}

type SportEventScoreDeleteActionResult struct {
	core.ResultMessage
}

func sportEventScoreDeleteRoute(routerGroup *gin.RouterGroup) {
	type ActionParam = SportEventScoreDeleteActionParam
	type ActionResult = SportEventScoreDeleteActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     passRes.AdminOnly,
	}

	routerGroup.POST("sport_event_score_delete", action.Handle(actionConfig, func(c *gin.Context) error {
		var param = ActionParam{}
		var err = c.ShouldBindWith(&param, binding.JSON)
		if err != nil {
			err = fmt.Errorf("数据绑定错误，%w", err)
			logrus.Error(err)
			return err
		}

		err = param.Validate()
		if err != nil {
			return core.ValidationError(fmt.Sprint(err))
		}

		var db = core.GetDb()

		var sec = domainSport.SportEventScoreTable()

		err = db.BatchDelete(sec, sec.Id.In(param.IdList))
		if err != nil {
			err = fmt.Errorf("批量删除比赛得分发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		c.JSON(http.StatusOK, ActionResult{
			Success: true,
			Message: "删除成功",
		})

		return nil
	}))
}
