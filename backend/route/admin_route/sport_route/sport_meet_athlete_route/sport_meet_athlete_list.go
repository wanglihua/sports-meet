package sport_meet_athlete_route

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
	"cube/service/sport_meet_service"

	"github.com/doug-martin/goqu/v9"
	"github.com/doug-martin/goqu/v9/exp"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/sirupsen/logrus"
)

type SportMeetAthleteListActionParam struct {
	core.ListParam
	Code string `json:"code"`
	Name string `json:"name"`
}

type SportMeetAthleteListItem struct {
	Id          int64         `db:"id" json:"id"`
	SportMeetId int64         `db:"sport_meet_id" json:"sportMeetId"`
	Grade       int32         `db:"grade" json:"grade"`
	ClassNum    int32         `db:"class_num" json:"classNum"`
	Gender      int32         `db:"gender" json:"gender"`
	Code        string        `db:"code" json:"code"`
	Name        string        `db:"name" json:"name"`
	CreateTime  core.DateTime `db:"create_time" json:"createTime"`
	UpdateTime  core.DateTime `db:"update_time" json:"updateTime"`
}

func (p *SportMeetAthleteListItem) ColMap() map[string]exp.IdentifierExpression {
	var sma = sport_domain.SportMeetAthleteTable()
	return map[string]exp.IdentifierExpression{
		"id":            sma.Id,
		"sport_meet_id": sma.SportMeetId,
		"grade":         sma.Grade,
		"class_num":     sma.ClassNum,
		"gender":        sma.Gender,
		"code":          sma.Code,
		"name":          sma.Name,
		"create_time":   sma.CreateTime,
		"update_time":   sma.UpdateTime,
	}
}

type SportMeetAthleteListActionResult struct {
	core.ResultMessage
	SportMeetAthleteList  []SportMeetAthleteListItem `json:"sportMeetAthleteList"`
	SportMeetAthleteCount int                        `json:"sportMeetAthleteCount"`
}

func sportMeetAthleteListRoute(router *gin.RouterGroup) {
	type ActionParam = SportMeetAthleteListActionParam
	type ActionResult = SportMeetAthleteListActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     pass_res.AdminOnly,
	}

	var sportMeetService = sport_meet_service.GetSportMeetService()

	router.POST("sport_meet_athlete_list", action.Handle(actionConfig, func(c *gin.Context) error {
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

		var sma = sport_domain.SportMeetAthleteTable()

		var sportMeetAthleteListItem = SportMeetAthleteListItem{}

		var criterionList = make([]exp.Expression, 0)

		param.Code = strings.TrimSpace(param.Code)
		if param.Code != "" {
			criterionList = append(criterionList, sma.Code.Eq(param.Code))
		}

		param.Name = strings.TrimSpace(param.Name)
		if param.Name != "" {
			criterionList = append(criterionList, sma.Name.Like("%"+param.Name+"%"))
		}

		var query = db.From(sma).
			Where(sma.SportMeetId.Eq(sportMeetId))

		var sportMeetAthleteCount int
		var sportMeetAthleteList = make([]SportMeetAthleteListItem, 0)

		err = task.Run(
			c.Request.Context(),
			func(ctx context.Context) error {
				var err error
				_, err = query.
					Select(goqu.COUNT(exp.Star())).
					Where(criterionList...).
					ScanVal(&sportMeetAthleteCount)
				if err != nil {
					return core.HandleError(err)
				}

				return nil
			},
			func(ctx context.Context) error {
				var err error

				var colMap = sportMeetAthleteListItem.ColMap()
				var colAliasList = core.GetColAliasList(colMap)

				var sort = param.GetSort(sportMeetAthleteListItem, colMap)

				var sportMeetAthleteIdList = make([]int64, 0)
				err = query.
					Select(sma.Id).
					Where(criterionList...).
					Order(sort).
					Offset(param.PageIndex() * param.PageSize()).
					Limit(param.PageSize()).
					ScanVals(&sportMeetAthleteIdList)
				if err != nil {
					return core.HandleError(fmt.Errorf("获取运动员Id列表发生错误，%w", err))
				}

				if len(sportMeetAthleteIdList) == 0 {
					sportMeetAthleteIdList = append(sportMeetAthleteIdList, 0)
				}

				err = query.
					Select(colAliasList...).
					Where(sma.Id.In(sportMeetAthleteIdList)).
					Order(sort).
					ScanStructs(&sportMeetAthleteList)
				if err != nil {
					return core.HandleError(fmt.Errorf("获取运动员列表发生错误，%w", err))
				}

				return nil
			},
		)
		if err != nil {
			return err
		}

		c.JSON(http.StatusOK, ActionResult{
			Success:               true,
			Message:               "success",
			SportMeetAthleteCount: sportMeetAthleteCount,
			SportMeetAthleteList:  sportMeetAthleteList,
		})

		return nil
	}))
}
