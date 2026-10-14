package routeSportEvent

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

type SportEventDeleteActionParam struct {
	IdList []int64 `json:"idList"`
}

func (p *SportEventDeleteActionParam) Validate() error {
	if len(p.IdList) == 0 {
		return fmt.Errorf("请选择要删除的比赛")
	}
	return nil
}

type SportEventDeleteActionResult struct {
	core.ResultMessage
}

func sportEventDeleteRoute(routerGroup *gin.RouterGroup) {
	type ActionParam = SportEventDeleteActionParam
	type ActionResult = SportEventDeleteActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     passRes.AdminOnly,
	}

	routerGroup.POST("sport_event_delete", action.Handle(actionConfig, func(c *gin.Context) error {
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

		var se = domainSport.SportEventTable()

		err = db.BatchDelete(se, se.Id.In(param.IdList))
		if err != nil {
			err = fmt.Errorf("批量删除比赛发生错误，%w", err)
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
