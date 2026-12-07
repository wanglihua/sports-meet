package sport_event_route

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"cube/core"
	"cube/core/task"
	"cube/domain/pass_res"
	"cube/domain/sport_domain"
	"cube/domain/sport_domain/athlete_gender"
	"cube/domain/sport_domain/athlete_grade"
	"cube/domain/sport_domain/sport_event_stage"
	"cube/domain/sport_domain/sport_event_type"
	"cube/route/action"
	"cube/service/sport_meet_service"

	"github.com/doug-martin/goqu/v9"
	"github.com/doug-martin/goqu/v9/exp"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/sirupsen/logrus"
)

type SportEventListActionParam struct {
	core.ListParam
	Name   string `json:"name"`
	Grade  int32  `json:"grade"`
	Gender int32  `json:"gender"`
	Type   int32  `json:"type"`
	Stage  int32  `json:"stage"`
}

type SportEventListItem struct {
	Id          int64         `db:"id" json:"id"`
	SportMeetId int64         `db:"sport_meet_id" json:"sportMeetId"`
	Name        string        `db:"name" json:"name"`
	GradeId     int32         `db:"grade" json:"-"`
	Grade       string        `db:"-" json:"grade"`
	GenderId    int32         `db:"gender" json:"-"`
	Gender      string        `db:"-" json:"gender"`
	GenderTag   string        `db:"-" json:"genderTag"`
	TypeId      int32         `db:"type" json:"-"`
	Type        string        `db:"-" json:"type"`
	TypeTag     string        `db:"-" json:"typeTag"`
	StageId     int32         `db:"stage" json:"-"`
	Stage       string        `db:"-" json:"stage"`
	StageTag    string        `db:"-" json:"stageTag"`
	OrderNum    int32         `db:"order_num" json:"orderNum"`
	CreateTime  core.DateTime `db:"create_time" json:"createTime"`
	UpdateTime  core.DateTime `db:"update_time" json:"updateTime"`
}

func (p *SportEventListItem) ColMap() map[string]exp.IdentifierExpression {
	var se = sport_domain.SportEventTable()
	return map[string]exp.IdentifierExpression{
		"id":            se.Id,
		"sport_meet_id": se.SportMeetId,
		"name":          se.Name,
		"grade":         se.Grade,
		"gender":        se.Gender,
		"type":          se.Type,
		"stage":         se.Stage,
		"order_num":     se.OrderNum,
		"create_time":   se.CreateTime,
		"update_time":   se.UpdateTime,
	}
}

type SportEventListActionResult struct {
	core.ResultMessage
	SportEventList  []SportEventListItem                `json:"sportEventList"`
	SportEventCount int                                 `json:"sportEventCount"`
	GradeList       []athlete_grade.AthleteGrade        `json:"gradeList"`
	GenderList      []athlete_gender.AthleteGender      `json:"genderList"`
	TypeList        []sport_event_type.SportEventType   `json:"typeList"`
	StageList       []sport_event_stage.SportEventStage `json:"stageList"`
}

func sportEventListRoute(router *gin.RouterGroup) {
	type ActionParam = SportEventListActionParam
	type ActionResult = SportEventListActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     pass_res.AdminOnly,
	}

	var sportMeetService = sport_meet_service.GetSportMeetService()

	router.POST("sport_event_list", action.Handle(actionConfig, func(c *gin.Context) error {
		sportMeetId, err := sportMeetService.GetCurrentSportMeetId()
		if err != nil {
			err = fmt.Errorf("获取当前举行中运动会Id，发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		var param ActionParam
		err = c.ShouldBindWith(&param, binding.JSON)
		if err != nil {
			err = fmt.Errorf("数据绑定错误，%w", err)
			logrus.Error(err)
			return err
		}

		var db = core.GetDb()

		var se = sport_domain.SportEventTable()

		var sportEventListItem = SportEventListItem{}

		var criterionList = make([]exp.Expression, 0)

		param.Name = strings.TrimSpace(param.Name)
		if param.Name != "" {
			criterionList = append(criterionList, se.Name.Like("%"+param.Name+"%"))
		}

		var query = db.From(se).
			Where(se.SportMeetId.Eq(sportMeetId))

		if athlete_grade.IsNone(param.Grade) == false {
			query = query.Where(se.Grade.Eq(param.Grade))
		}

		if athlete_gender.IsNone(param.Gender) == false {
			query = query.Where(se.Gender.Eq(param.Gender))
		}

		if sport_event_type.IsNone(param.Type) == false {
			query = query.Where(se.Type.Eq(param.Type))
		}

		if sport_event_stage.IsNone(param.Stage) == false {
			query = query.Where(se.Stage.Eq(param.Stage))
		}

		var sportEventCount int
		var sportEventList = make([]SportEventListItem, 0)

		err = task.Run(
			c.Request.Context(),
			func(ctx context.Context) error {
				var err error
				_, err = query.
					Select(goqu.COUNT(exp.Star())).
					Where(criterionList...).
					ScanVal(&sportEventCount)
				if err != nil {
					return core.HandleError(err)
				}

				return nil
			},
			func(ctx context.Context) error {
				var err error

				var colAliasList = core.GetColAliasList(sportEventListItem.ColMap())
				var sort = se.OrderNum.Asc()

				var sportEventIdList = make([]int64, 0)
				err = query.
					Select(se.Id).
					Where(criterionList...).
					Order(sort).
					Offset(param.PageIndex() * param.PageSize()).
					Limit(param.PageSize()).
					ScanVals(&sportEventIdList)
				if err != nil {
					return core.HandleError(fmt.Errorf("获取比赛Id列表发生错误，%w", err))
				}

				if len(sportEventIdList) == 0 {
					sportEventIdList = append(sportEventIdList, 0)
				}

				err = query.
					Select(colAliasList...).
					Where(se.Id.In(sportEventIdList)).
					Order(sort).
					ScanStructs(&sportEventList)
				if err != nil {
					return core.HandleError(fmt.Errorf("获取比赛列表发生错误，%w", err))
				}

				return nil
			},
		)
		if err != nil {
			return err
		}

		for index, _ := range sportEventList {
			var item = &sportEventList[index]

			var grade = athlete_grade.GetById(item.GradeId)
			item.Grade = grade.Name

			var gender = athlete_gender.GetById(item.GenderId)
			item.Gender = gender.Name
			item.GenderTag = gender.Tag

			var typ = sport_event_type.GetById(item.TypeId)
			item.Type = typ.Name
			item.TypeTag = typ.Tag

			var stage = sport_event_stage.GetById(item.StageId)
			item.Stage = stage.Name
			item.StageTag = stage.Tag
		}

		c.JSON(http.StatusOK, ActionResult{
			Success:         true,
			Message:         "success",
			SportEventCount: sportEventCount,
			SportEventList:  sportEventList,
			GradeList:       athlete_grade.GetList(),
			GenderList:      athlete_gender.GetList(),
			TypeList:        sport_event_type.GetList(),
			StageList:       sport_event_stage.GetList(),
		})

		return nil
	}))
}
