package sport_meet_athlete_route

import (
	"fmt"
	"net/http"

	"cube/core"
	"cube/domain/sport_domain"
	"cube/domain/pass_res"
	"cube/route/action"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/sirupsen/logrus"
)

type SportMeetAthleteDetailActionParam struct {
	Id int64 `json:"id"`
}

type SportMeetAthleteDetailActionResult struct {
	core.ResultMessage
	SportMeetAthlete SportMeetAthleteDetailModel `json:"sportMeetAthlete"`
}

func sportMeetAthleteDetailRoute(router *gin.RouterGroup) {
	type ActionParam = SportMeetAthleteDetailActionParam
	type ActionResult = SportMeetAthleteDetailActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     pass_res.AdminOnly,
	}

	router.POST("sport_meet_athlete_detail", action.Handle(actionConfig, func(c *gin.Context) error {
		var param = ActionParam{}
		var err = c.ShouldBindWith(&param, binding.JSON)
		if err != nil {
			err = fmt.Errorf("数据绑定错误，%w", err)
			logrus.Error(err)
			return err
		}

		var db = core.GetDb()

		var sma = sport_domain.SportMeetAthleteTable()

		var sportMeetAthlete sport_domain.SportMeetAthleteEntity
		if param.Id <= 0 {
			sportMeetAthlete = sport_domain.SportMeetAthleteEntity{
				Id:          0,
				SportMeetId: 0,
				Grade:       0,
				ClassNum:    0,
				Gender:      0,
				Code:        "",
				Name:        "",
			}
		} else {
			found, err := db.GetById(sma, param.Id, &sportMeetAthlete)

			if err != nil {
				err = fmt.Errorf("按Id获取运动员发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			if !found {
				return fmt.Errorf("指定的运动员 #%d 不存在", param.Id)
			}
		}

		c.JSON(http.StatusOK, ActionResult{
			Success: true,
			Message: "success",
			SportMeetAthlete: SportMeetAthleteDetailModel{
				Id:          sportMeetAthlete.Id,
				SportMeetId: sportMeetAthlete.SportMeetId,
				Grade:       sportMeetAthlete.Grade,
				ClassNum:    sportMeetAthlete.ClassNum,
				Gender:      sportMeetAthlete.Gender,
				Code:        sportMeetAthlete.Code,
				Name:        sportMeetAthlete.Name,
			},
		})

		return nil
	}))
}
