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

type SportMeetDetailActionParam struct {
	Id int64 `json:"id"`
}

type SportMeetDetailActionResult struct {
	core.ResultMessage
    SportMeet SportMeetDetailModel `json:"sportMeet"`
}

func sportMeetDetailRoute(routerGroup *gin.RouterGroup) {
	type ActionParam = SportMeetDetailActionParam
	type ActionResult = SportMeetDetailActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     passRes.AdminOnly,
	}

	routerGroup.POST("sport_meet_detail", action.Handle(actionConfig, func(c *gin.Context) error {
		var param = ActionParam{}
		var err = c.ShouldBindWith(&param, binding.JSON)
		if err != nil {
			err = fmt.Errorf("数据绑定错误，%w", err)
			logrus.Error(err)
			return err
		}

		var db = core.GetDb()

		var sm = domainSport.SportMeetTable()

		var sportMeet domainSport.SportMeetEntity
		if param.Id <= 0 {
			sportMeet = domainSport.SportMeetEntity{ 
                Id: 0,
                Name: "",
                Current: false,
			}
		} else {
			found, err := db.GetById(sm, param.Id, &sportMeet)

			if err != nil {
				err = fmt.Errorf("按Id获取运动会发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			if !found {
				return fmt.Errorf("指定的运动会 #%d 不存在", param.Id)
			}
		}

		c.JSON(http.StatusOK, ActionResult{
			Success:     true,
			Message:     "success",
			SportMeet: SportMeetDetailModel{ 
                Id: sportMeet.Id,
                Name: sportMeet.Name,
                Current: sportMeet.Current,
            },
		})

		return nil
	}))
}
