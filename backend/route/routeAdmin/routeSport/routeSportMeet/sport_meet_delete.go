package routeSportMeet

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

type SportMeetDeleteActionParam struct {
	IdList []int64 `json:"idList"`
}

func (p *SportMeetDeleteActionParam) Validate() error {
	if len(p.IdList) == 0 {
		return fmt.Errorf("请选择要删除的运动会")
	}
	return nil
}

type SportMeetDeleteActionResult struct {
	core.ResultMessage
}

func sportMeetDeleteRoute(routerGroup *gin.RouterGroup) {
	type ActionParam = SportMeetDeleteActionParam
	type ActionResult = SportMeetDeleteActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     passRes.AdminOnly,
	}

	routerGroup.POST("sport_meet_delete", action.Handle(actionConfig, func(c *gin.Context) error {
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

		var sm = domainSport.SportMeetTable()

		err = db.BatchDelete(sm, sm.Id.In(param.IdList))
		if err != nil {
			err = fmt.Errorf("批量删除运动会发生错误，%w", err)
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
