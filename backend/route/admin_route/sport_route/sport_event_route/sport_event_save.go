package sport_event_route

import (
	"fmt"
	"net/http"
	"strings"
	"unicode/utf8"

	"cube/core"
	"cube/domain/pass_res"
	"cube/domain/sport_domain"
	"cube/domain/sport_domain/athlete_gender"
	"cube/domain/sport_domain/athlete_grade"
	"cube/domain/sport_domain/sport_event_stage"
	"cube/domain/sport_domain/sport_event_type"
	"cube/route/action"
	"cube/service/sport_meet_service"

	"github.com/doug-martin/goqu/v9"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/sirupsen/logrus"
)

type SportEventSaveActionParam struct {
	SportEventDetailModel
}

func (p *SportEventSaveActionParam) Validate() error {

	// Name
	p.Name = strings.TrimSpace(p.Name)

	if p.Name == "" {
		return fmt.Errorf("名称不能为空")
	}

	if utf8.RuneCountInString(p.Name) > 255 {
		return fmt.Errorf("名称不能超过255个字符")
	}

	var isGradeNone = athlete_grade.IsNone(p.Grade)
	if isGradeNone {
		return fmt.Errorf("年级不能为空")
	}

	var isGenderNone = athlete_gender.IsNone(p.Gender)
	if isGenderNone {
		return fmt.Errorf("性别不能为空")
	}

	var isTypeNone = sport_event_type.IsNone(p.Type)
	if isTypeNone {
		return fmt.Errorf("类型不能为空")
	}

	var isStageNone = sport_event_stage.IsNone(p.Stage)
	if isStageNone {
		return fmt.Errorf("预决赛不能为空")
	}

	return nil
}

type SportEventSaveActionResult struct {
	core.ResultMessage
	Id int64 `json:"id"`
}

func sportEventSaveRoute(router *gin.RouterGroup) {
	type ActionParam = SportEventSaveActionParam
	type ActionResult = SportEventSaveActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     pass_res.AdminOnly,
	}

	var sportMeetService = sport_meet_service.GetSportMeetService()

	router.POST("sport_event_save", action.Handle(actionConfig, func(c *gin.Context) error {
		sportMeetId, err := sportMeetService.GetCurrentSportMeetId()
		if err != nil {
			err = fmt.Errorf("获取当前举行中运动会Id，发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		var param = ActionParam{}
		err = c.ShouldBindWith(&param, binding.JSON)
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

		var idSaved = param.Id
		if param.Id <= 0 {
			idSaved, err = db.Save(se, core.Record{
				se.SportMeetId: sportMeetId,
				se.Name:        param.Name,
				se.Grade:       param.Grade,
				se.Gender:      param.Gender,
				se.Type:        param.Type,
				se.Stage:       param.Stage,
				se.OrderNum:    param.OrderNum,
			})

			if err != nil {
				err = fmt.Errorf("比赛新增保存发生错误，%w", err)
				logrus.Error(err)
				return err
			}
		} else {
			var sportEvent sport_domain.SportEventEntity

			var found, err = db.From(se).
				Select(goqu.Star()).
				Where(se.Id.Eq(param.Id)).
				Limit(1).
				ScanStruct(&sportEvent)

			if err != nil {
				err = fmt.Errorf("按Id判断比赛是否存在发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			if !found {
				return fmt.Errorf("指定的比赛 %d 不存在", param.Id)
			}

			if sportEvent.SportMeetId != sportMeetId {
				err = fmt.Errorf("比赛#%d 不属于当前运动会#%d", param.Id, sportMeetId)
				logrus.Error(err)
				return err
			}

			_, err = db.Update(se, core.Record{
				se.Id:          param.Id,
				se.SportMeetId: sportMeetId,
				se.Name:        param.Name,
				se.Grade:       param.Grade,
				se.Gender:      param.Gender,
				se.Type:        param.Type,
				se.Stage:       param.Stage,
				se.OrderNum:    param.OrderNum,
			})

			if err != nil {
				err = fmt.Errorf("比赛更新保存发生错误，%w", err)
				logrus.Error(err)
				return err
			}
		}

		c.JSON(http.StatusOK, ActionResult{
			Success: true,
			Message: "保存成功",
			Id:      idSaved,
		})

		return nil
	}))
}
