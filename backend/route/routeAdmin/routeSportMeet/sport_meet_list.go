package routeSportMeet

import (
	"fmt"
	"net/http"
	"strings"

	"sport/core"
	"sport/domain/domainSport"
	"sport/domain/passRes"
	"sport/route/action"

	"github.com/doug-martin/goqu/v9"
	"github.com/doug-martin/goqu/v9/exp"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/sirupsen/logrus"
)

type SportMeetListActionParam struct {
	core.ListParam
	Name string `json:"name"`
}

type SportMeetListItem struct {
	Id         int64         `db:"id" json:"id"`
	Name       string        `db:"name" json:"name"`
	Current    bool          `db:"current" json:"current"`
	CreateTime core.DateTime `db:"create_time" json:"createTime"`
	UpdateTime core.DateTime `db:"update_time" json:"updateTime"`
}

func (p *SportMeetListItem) ColMap() map[string]exp.IdentifierExpression {
	var sm = domainSport.SportMeetTable()
	return map[string]exp.IdentifierExpression{
		"id":          sm.Id,
		"name":        sm.Name,
		"current":     sm.Current,
		"create_time": sm.CreateTime,
		"update_time": sm.UpdateTime,
	}
}

type SportMeetListActionResult struct {
	core.ResultMessage
	SportMeetList  []SportMeetListItem `json:"sportMeetList"`
	SportMeetCount int                 `json:"sportMeetCount"`
}

func sportMeetListRoute(routerGroup *gin.RouterGroup) {
	type ActionParam = SportMeetListActionParam
	type ActionResult = SportMeetListActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     passRes.AdminOnly,
	}

	routerGroup.POST("sport_meet_list", action.Handle(actionConfig, func(c *gin.Context) error {
		var param ActionParam
		var err = c.ShouldBindWith(&param, binding.JSON)
		if err != nil {
			err = fmt.Errorf("数据绑定错误，%w", err)
			logrus.Error(err)
			return err
		}

		var db = core.GetDb()

		var sm = domainSport.SportMeetTable()

		var sportMeetListItem = SportMeetListItem{}

		var colMap = sportMeetListItem.ColMap()
		var colAliasList = core.GetColAliasList(colMap)

		var criterionList = make([]exp.Expression, 0)

		param.Name = strings.TrimSpace(param.Name)
		if param.Name != "" {
			criterionList = append(criterionList, sm.Name.Like("%"+param.Name+"%"))
		}

		var query = db.From(sm)

		var sportMeetCount int
		_, err = query.
			Select(goqu.COUNT(exp.Star())).
			Where(criterionList...).
			ScanVal(&sportMeetCount)
		if err != nil {
			logrus.Error(err)
			return err
		}

		var sort = param.GetSort(sportMeetListItem, colMap)

		var sportMeetIdList = make([]int64, 0)
		err = query.
			Select(sm.Id).
			Where(criterionList...).
			Order(sort).
			Offset(param.PageIndex() * param.PageSize()).
			Limit(param.PageSize()).
			ScanVals(&sportMeetIdList)
		if err != nil {
			err = fmt.Errorf("获取运动会Id列表发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		if len(sportMeetIdList) == 0 {
			sportMeetIdList = append(sportMeetIdList, 0)
		}

		var sportMeetList = make([]SportMeetListItem, 0)
		err = query.
			Select(colAliasList...).
			Where(sm.Id.In(sportMeetIdList)).
			Order(sort).
			ScanStructs(&sportMeetList)
		if err != nil {
			err = fmt.Errorf("获取运动会列表发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		c.JSON(http.StatusOK, ActionResult{
			Success:        true,
			Message:        "success",
			SportMeetCount: sportMeetCount,
			SportMeetList:  sportMeetList,
		})

		return nil
	}))
}
