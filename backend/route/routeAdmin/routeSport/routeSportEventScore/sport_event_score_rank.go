package routeSportEventScore

import (
	"fmt"
	"net/http"

	"sport/core"
	"sport/domain/passRes"
	"sport/route/action"
	"sport/service/serviceSportEventScore"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/sirupsen/logrus"
)

type SportEventScoreRankActionParam struct {
	EventId int64 `json:"eventId"`
}

func (p *SportEventScoreRankActionParam) Validate() error {

	if p.EventId <= 0 {
		return fmt.Errorf("比赛Id不能为空")
	}

	return nil
}

type SportEventScoreRankActionResult struct {
	core.ResultMessage
}

func sportEventScoreRankRoute(routerGroup *gin.RouterGroup) {
	type ActionParam = SportEventScoreRankActionParam
	type ActionResult = SportEventScoreRankActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     passRes.AdminOnly,
	}

	var sportEventScoreService = serviceSportEventScore.GetSportEventScoreService()

	routerGroup.POST("sport_event_score_rank", action.Handle(actionConfig, func(c *gin.Context) error {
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

		err = sportEventScoreService.Rank(param.EventId)
		if err != nil {
			err = fmt.Errorf("比赛得分排名发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		c.JSON(http.StatusOK, ActionResult{
			Success: true,
			Message: "生成排名成功",
		})

		return nil
	}))
}
