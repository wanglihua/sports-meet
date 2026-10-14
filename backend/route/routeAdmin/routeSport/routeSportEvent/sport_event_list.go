package routeSportEvent

import (
	"fmt"
	"net/http"
	"strings"

	"sport/core"
	"sport/domain/domainSport"
	"sport/domain/passRes"
	"sport/route/action"
	"sport/service/serviceSportMeet"

	"github.com/doug-martin/goqu/v9"
	"github.com/doug-martin/goqu/v9/exp"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/sirupsen/logrus"
)

type SportEventListActionParam struct {
	core.ListParam
	Name string `json:"name"`
}

type SportEventListItem struct {
	Id          int64         `db:"id" json:"id"`
	SportMeetId int64         `db:"sport_meet_id" json:"sportMeetId"`
	Name        string        `db:"name" json:"name"`
	Grade       int32         `db:"grade" json:"grade"`
	Gender      int32         `db:"gender" json:"gender"`
	Type        int32         `db:"type" json:"type"`
	OrderNum    int32         `db:"order_num" json:"orderNum"`
	CreateTime  core.DateTime `db:"create_time" json:"createTime"`
	UpdateTime  core.DateTime `db:"update_time" json:"updateTime"`
}

func (p *SportEventListItem) ColMap() map[string]exp.IdentifierExpression {
	var se = domainSport.SportEventTable()
	return map[string]exp.IdentifierExpression{
		"id":            se.Id,
		"sport_meet_id": se.SportMeetId,
		"name":          se.Name,
		"grade":         se.Grade,
		"gender":        se.Gender,
		"type":          se.Type,
		"order_num":     se.OrderNum,
		"create_time":   se.CreateTime,
		"update_time":   se.UpdateTime,
	}
}

type SportEventListActionResult struct {
	core.ResultMessage
	SportEventList  []SportEventListItem `json:"sportEventList"`
	SportEventCount int                  `json:"sportEventCount"`
}

func sportEventListRoute(routerGroup *gin.RouterGroup) {
	type ActionParam = SportEventListActionParam
	type ActionResult = SportEventListActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     passRes.AdminOnly,
	}

	var sportMeetService = serviceSportMeet.GetSportMeetService()

	routerGroup.POST("sport_event_list", action.Handle(actionConfig, func(c *gin.Context) error {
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

		var se = domainSport.SportEventTable()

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

		var sportEventCount int
		_, err = query.
			Select(goqu.COUNT(exp.Star())).
			Where(criterionList...).
			ScanVal(&sportEventCount)
		if err != nil {
			logrus.Error(err)
			return err
		}

		var sort = param.GetSort(sportEventListItem, colMap)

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

		c.JSON(http.StatusOK, ActionResult{
			Success:         true,
			Message:         "success",
			SportEventCount: sportEventCount,
			SportEventList:  sportEventList,
		})

		return nil
	}))
}
