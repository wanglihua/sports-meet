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

type SportEventDetailActionParam struct {
	Id int64 `json:"id"`
}

type SportEventDetailActionResult struct {
	core.ResultMessage
	SportEvent SportEventDetailModel         `json:"sportEvent"`
	GradeList  []domainSport.AthleteGrade    `json:"gradeList"`
	GenderList []domainSport.AthleteGender   `json:"genderList"`
	TypeList   []domainSport.SportEventType  `json:"typeList"`
	StageList  []domainSport.SportEventStage `json:"stageList"`
}

func sportEventDetailRoute(routerGroup *gin.RouterGroup) {
	type ActionParam = SportEventDetailActionParam
	type ActionResult = SportEventDetailActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     passRes.AdminOnly,
	}

	routerGroup.POST("sport_event_detail", action.Handle(actionConfig, func(c *gin.Context) error {
		var param = ActionParam{}
		var err = c.ShouldBindWith(&param, binding.JSON)
		if err != nil {
			err = fmt.Errorf("数据绑定错误，%w", err)
			logrus.Error(err)
			return err
		}

		var db = core.GetDb()

		var se = domainSport.SportEventTable()

		var sportEvent domainSport.SportEventEntity
		if param.Id <= 0 {
			sportEvent = domainSport.SportEventEntity{
				Id:          0,
				SportMeetId: 0,
				Name:        "",
				Grade:       0,
				Gender:      0,
				Type:        0,
				Stage:       0,
				OrderNum:    0,
			}
		} else {
			found, err := db.GetById(se, param.Id, &sportEvent)

			if err != nil {
				err = fmt.Errorf("按Id获取比赛发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			if !found {
				return fmt.Errorf("指定的比赛 #%d 不存在", param.Id)
			}
		}

		c.JSON(http.StatusOK, ActionResult{
			Success: true,
			Message: "success",
			SportEvent: SportEventDetailModel{
				Id:       sportEvent.Id,
				Name:     sportEvent.Name,
				Grade:    sportEvent.Grade,
				Gender:   sportEvent.Gender,
				Type:     sportEvent.Type,
				Stage:    sportEvent.Stage,
				OrderNum: sportEvent.OrderNum,
			},
			GradeList:  domainSport.AthleteGrade{}.GetList(),
			GenderList: domainSport.AthleteGender{}.GetList(),
			TypeList:   domainSport.SportEventType{}.GetList(),
			StageList:  domainSport.SportEventStage{}.GetList(),
		})

		return nil
	}))
}
