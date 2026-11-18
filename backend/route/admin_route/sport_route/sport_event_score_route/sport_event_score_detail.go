package sport_event_score_route

import (
	"fmt"
	"net/http"

	"cube/core"
	"cube/domain/pass_res"
	"cube/domain/sport_domain"
	"cube/domain/sport_domain/athlete_grade"
	"cube/route/action"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/shopspring/decimal"
	"github.com/sirupsen/logrus"
)

type SportEventScoreDetailActionParam struct {
	EventId int64 `json:"eventId"`
	Id      int64 `json:"id"`
}

func (p *SportEventScoreDetailActionParam) Validate() error {

	if p.EventId <= 0 {
		return fmt.Errorf("比赛Id不能为空")
	}

	return nil
}

type SportEventScoreDetailActionResult struct {
	core.ResultMessage
	SportEventScore SportEventScoreDetailModel   `json:"sportEventScore"`
	GradeList       []athlete_grade.AthleteGrade `json:"gradeList"`
	ClassList       []int                        `json:"classList"`
}

func sportEventScoreDetailRoute(router *gin.RouterGroup) {
	type ActionParam = SportEventScoreDetailActionParam
	type ActionResult = SportEventScoreDetailActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     pass_res.AdminOnly,
	}

	router.POST("sport_event_score_detail", action.Handle(actionConfig, func(c *gin.Context) error {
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

		var se = sport_domain.SportEventTable()
		var sportEvent sport_domain.SportEventEntity
		has, err := db.GetById(se, param.EventId, &sportEvent)
		if err != nil {
			err = fmt.Errorf("按Id获取比赛信息，发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		if !has {
			err = core.ValidationError(fmt.Sprintf("指定的比赛信息#%d不存在", param.EventId))
			logrus.Error(err)
			return err
		}

		var sec = sport_domain.SportEventScoreTable()

		var sportEventScore sport_domain.SportEventScoreEntity
		if param.Id <= 0 {
			sportEventScore = sport_domain.SportEventScoreEntity{
				Id:           0,
				SportMeetId:  sportEvent.SportMeetId,
				SportEventId: sportEvent.Id,
				Code:         "",
				Grade:        sportEvent.Grade,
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

		var classList = make([]int, 0)
		for c := range 24 {
			classList = append(classList, c+1)
		}

		c.JSON(http.StatusOK, ActionResult{
			Success: true,
			Message: "success",
			SportEventScore: SportEventScoreDetailModel{
				Id:           sportEventScore.Id,
				SportMeetId:  sportEvent.SportMeetId,
				SportEventId: sportEvent.Id,
				Code:         sportEventScore.Code,
				Grade:        sportEvent.Grade,
				ClassNum:     sportEventScore.ClassNum,
				Gender:       sportEventScore.Gender,
				Name:         sportEventScore.Name,
				Score:        sportEventScore.Score,
			},
			GradeList: athlete_grade.GetList(),
			ClassList: classList,
		})

		return nil
	}))
}
