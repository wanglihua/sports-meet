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
	"github.com/shopspring/decimal"
	"github.com/sirupsen/logrus"
)

type SportEventScoreDetailActionParam struct {
	Id int64 `json:"id"`
}

type SportEventScoreDetailActionResult struct {
	core.ResultMessage
	SportEventScore SportEventScoreDetailModel `json:"sportEventScore"`
}

func sportEventScoreDetailRoute(routerGroup *gin.RouterGroup) {
	type ActionParam = SportEventScoreDetailActionParam
	type ActionResult = SportEventScoreDetailActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     passRes.AdminOnly,
	}

	routerGroup.POST("sport_event_score_detail", action.Handle(actionConfig, func(c *gin.Context) error {
		var param = ActionParam{}
		var err = c.ShouldBindWith(&param, binding.JSON)
		if err != nil {
			err = fmt.Errorf("数据绑定错误，%w", err)
			logrus.Error(err)
			return err
		}

		var db = core.GetDb()

		var sec = domainSport.SportEventScoreTable()

		var sportEventScore domainSport.SportEventScoreEntity
		if param.Id <= 0 {
			sportEventScore = domainSport.SportEventScoreEntity{
				Id:           0,
				SportMeetId:  0,
				SportEventId: 0,
				Code:         "",
				Grade:        0,
				ClassNum:     0,
				Gender:       0,
				Name:         "",
				Score:        decimal.NewFromInt(0),
				Rank:         0,
			}
		} else {
			found, err := db.GetById(sec, param.Id, &sportEventScore)

			if err != nil {
				err = fmt.Errorf("按Id获取比赛得分发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			if !found {
				return fmt.Errorf("指定的比赛得分 #%d 不存在", param.Id)
			}
		}

		c.JSON(http.StatusOK, ActionResult{
			Success: true,
			Message: "success",
			SportEventScore: SportEventScoreDetailModel{
				Id:           sportEventScore.Id,
				SportMeetId:  sportEventScore.SportMeetId,
				SportEventId: sportEventScore.SportEventId,
				Code:         sportEventScore.Code,
				Grade:        sportEventScore.Grade,
				ClassNum:     sportEventScore.ClassNum,
				Gender:       sportEventScore.Gender,
				Name:         sportEventScore.Name,
				Score:        sportEventScore.Score,
				Rank:         sportEventScore.Rank,
			},
		})

		return nil
	}))
}
