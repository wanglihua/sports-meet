package routeSportMeetAthlete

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

type SportMeetAthleteDeleteActionParam struct {
	IdList []int64 `json:"idList"`
}

func (p *SportMeetAthleteDeleteActionParam) Validate() error {
	if len(p.IdList) == 0 {
		return fmt.Errorf("请选择要删除的运动员")
	}
	return nil
}

type SportMeetAthleteDeleteActionResult struct {
	core.ResultMessage
}

func sportMeetAthleteDeleteRoute(routerGroup *gin.RouterGroup) {
	type ActionParam = SportMeetAthleteDeleteActionParam
	type ActionResult = SportMeetAthleteDeleteActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     passRes.AdminOnly,
	}

	routerGroup.POST("sport_meet_athlete_delete", action.Handle(actionConfig, func(c *gin.Context) error {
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

		var sma = domainSport.SportMeetAthleteTable()

		err = db.BatchDelete(sma, sma.Id.In(param.IdList))
		if err != nil {
			err = fmt.Errorf("批量删除运动员发生错误，%w", err)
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
