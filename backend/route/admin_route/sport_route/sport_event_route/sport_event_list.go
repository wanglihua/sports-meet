package sport_event_route

import (
	"fmt"
	"net/http"
	"strings"

	"cube/core"
	"cube/domain/pass_res"
	"cube/domain/sport_domain"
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
	SportEventList  []SportEventListItem           `json:"sportEventList"`
	SportEventCount int                            `json:"sportEventCount"`
	GradeList       []sport_domain.AthleteGrade    `json:"gradeList"`
	GenderList      []sport_domain.AthleteGender   `json:"genderList"`
	TypeList        []sport_domain.SportEventType  `json:"typeList"`
	StageList       []sport_domain.SportEventStage `json:"stageList"`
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

		var colMap = sportEventListItem.ColMap()
		var colAliasList = core.GetColAliasList(colMap)

		var criterionList = make([]exp.Expression, 0)

		param.Name = strings.TrimSpace(param.Name)
		if param.Name != "" {
			criterionList = append(criterionList, se.Name.Like("%"+param.Name+"%"))
		}

		var query = db.From(se).
			Where(se.SportMeetId.Eq(sportMeetId))

		var agd = sport_domain.AthleteGrade{}
		if agd.IsNone(param.Grade) == false {
			query = query.Where(se.Grade.Eq(param.Grade))
		}

		var agr = sport_domain.AthleteGender{}
		if agr.IsNone(param.Gender) == false {
			query = query.Where(se.Gender.Eq(param.Gender))
		}

		var set = sport_domain.SportEventType{}
		if set.IsNone(param.Type) == false {
			query = query.Where(se.Type.Eq(param.Type))
		}

		var ses = sport_domain.SportEventStage{}
		if ses.IsNone(param.Stage) == false {
			query = query.Where(se.Stage.Eq(param.Stage))
		}

		var sportEventCount int
		_, err = query.
			Select(goqu.COUNT(exp.Star())).
			Where(criterionList...).
			ScanVal(&sportEventCount)
		if err != nil {
			logrus.Error(err)
			return err
		}

		// var sort = param.GetSort(sportEventListItem, colMap)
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
			err = fmt.Errorf("获取比赛Id列表发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		if len(sportEventIdList) == 0 {
			sportEventIdList = append(sportEventIdList, 0)
		}

		var sportEventList = make([]SportEventListItem, 0)
		err = query.
			Select(colAliasList...).
			Where(se.Id.In(sportEventIdList)).
			Order(sort).
			ScanStructs(&sportEventList)
		if err != nil {
			err = fmt.Errorf("获取比赛列表发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		for index, _ := range sportEventList {
			var item = &sportEventList[index]

			var grade = agd.GetById(item.GradeId)
			item.Grade = grade.Name

			var gender = agr.GetById(item.GenderId)
			item.Gender = gender.Name
			item.GenderTag = gender.Tag

			var typ = set.GetById(item.TypeId)
			item.Type = typ.Name
			item.TypeTag = typ.Tag

			var stage = ses.GetById(item.StageId)
			item.Stage = stage.Name
			item.StageTag = stage.Tag
		}

		c.JSON(http.StatusOK, ActionResult{
			Success:         true,
			Message:         "success",
			SportEventCount: sportEventCount,
			SportEventList:  sportEventList,
			GradeList:       agd.GetList(),
			GenderList:      agr.GetList(),
			TypeList:        set.GetList(),
			StageList:       ses.GetList(),
		})

		return nil
	}))
}
