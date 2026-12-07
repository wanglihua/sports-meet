package sport_meet_route

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"cube/core"
	"cube/core/task"
	"cube/domain/pass_res"
	"cube/domain/sport_domain"
	"cube/route/action"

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
	var sm = sport_domain.SportMeetTable()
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

func sportMeetListRoute(router *gin.RouterGroup) {
	type ActionParam = SportMeetListActionParam
	type ActionResult = SportMeetListActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     pass_res.AdminOnly,
	}

	router.POST("sport_meet_list", action.Handle(actionConfig, func(c *gin.Context) error {
		var param ActionParam
		var err = c.ShouldBindWith(&param, binding.JSON)
		if err != nil {
			err = fmt.Errorf("数据绑定错误，%w", err)
			logrus.Error(err)
			return err
		}

		var db = core.GetDb()

		var sm = sport_domain.SportMeetTable()

		var sportMeetListItem = SportMeetListItem{}

		var criterionList = make([]exp.Expression, 0)

		param.Name = strings.TrimSpace(param.Name)
		if param.Name != "" {
			criterionList = append(criterionList, sm.Name.Like("%"+param.Name+"%"))
		}

		var query = db.From(sm)

		var sportMeetCount int
		var sportMeetList = make([]SportMeetListItem, 0)

		err = task.Run(
			c.Request.Context(),
			func(ctx context.Context) error {
				var err error
				_, err = query.
					Select(goqu.COUNT(exp.Star())).
					Where(criterionList...).
					ScanVal(&sportMeetCount)
				if err != nil {
					return core.HandleError(err)
				}

				return nil
			},
			func(ctx context.Context) error {
				var err error

				var colMap = sportMeetListItem.ColMap()
				var colAliasList = core.GetColAliasList(colMap)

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
					return core.HandleError(fmt.Errorf("获取运动会Id列表发生错误，%w", err))
				}

				if len(sportMeetIdList) == 0 {
					sportMeetIdList = append(sportMeetIdList, 0)
				}

				err = query.
					Select(colAliasList...).
					Where(sm.Id.In(sportMeetIdList)).
					Order(sort).
					ScanStructs(&sportMeetList)
				if err != nil {
					return core.HandleError(fmt.Errorf("获取运动会列表发生错误，%w", err))
				}

				return nil
			},
		)
		if err != nil {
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
