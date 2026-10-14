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

type SportMeetSetCurrentActionParam struct {
	Id int64 `json:"id"`
}

func (p *SportMeetSetCurrentActionParam) Validate() error {
	if p.Id <= 0 {
		return fmt.Errorf("请选择要设置为当前举行中的运动会")
	}
	return nil
}

type SportMeetSetCurrentActionResult struct {
	core.ResultMessage
}

func sportMeetSetCurrentRoute(routerGroup *gin.RouterGroup) {
	type ActionParam = SportMeetSetCurrentActionParam
	type ActionResult = SportMeetSetCurrentActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     passRes.AdminOnly,
	}

	routerGroup.POST("sport_meet_set_current", action.Handle(actionConfig, func(c *gin.Context) error {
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

		var sportMeetId int64
		found, err := db.From(sm).
			Select(sm.Id).
			Where(sm.Id.Eq(param.Id)).
			Limit(1).
			ScanVal(&sportMeetId)
		if err != nil {
			err = fmt.Errorf("按Id判断运动会是否存在发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		if !found {
			return core.ValidationError(fmt.Sprintf("指定的运动会 #%d 不存在", param.Id))
		}

		_, err = db.BatchUpdate(sm,
			core.Record{
				sm.Current: false,
			},
			sm.Current.Eq(true),
		)
		if err != nil {
			err = fmt.Errorf("取消其他运动会的当前举行状态发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		_, err = db.Update(sm, core.Record{
			sm.Id:      param.Id,
			sm.Current: true,
		})
		if err != nil {
			err = fmt.Errorf("设置运动会为当前举行中发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		c.JSON(http.StatusOK, ActionResult{
			Success: true,
			Message: "设置成功",
		})

		return nil
	}))
}
