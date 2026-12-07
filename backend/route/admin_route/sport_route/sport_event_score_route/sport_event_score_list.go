package sport_event_score_route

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

	"github.com/doug-martin/goqu/v9"
	"github.com/doug-martin/goqu/v9/exp"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/shopspring/decimal"
	"github.com/sirupsen/logrus"
)

type SportEventScoreListActionParam struct {
	core.ListParam
	EventId int64  `json:"eventId"`
	Code    string `json:"code"`
	Name    string `json:"name"`
}

type SportEventScoreListItem struct {
	Id         int64           `db:"id" json:"id"`
	Code       string          `db:"code" json:"code"`
	GradeId    int32           `db:"grade" json:"-"`
	Grade      string          `db:"-" json:"grade"`
	ClassNum   int32           `db:"class_num" json:"classNum"`
	Gender     int32           `db:"gender" json:"gender"`
	Name       string          `db:"name" json:"name"`
	Score      decimal.Decimal `db:"score" json:"score"`
	Rank       int32           `db:"rank" json:"rank"`
	CreateTime core.DateTime   `db:"create_time" json:"createTime"`
	UpdateTime core.DateTime   `db:"update_time" json:"updateTime"`
}

func (p *SportEventScoreListItem) ColMap() map[string]exp.IdentifierExpression {
	var sec = sport_domain.SportEventScoreTable()
	return map[string]exp.IdentifierExpression{
		"id":          sec.Id,
		"code":        sec.Code,
		"grade":       sec.Grade,
		"class_num":   sec.ClassNum,
		"gender":      sec.Gender,
		"name":        sec.Name,
		"score":       sec.Score,
		"rank":        sec.Rank,
		"create_time": sec.CreateTime,
		"update_time": sec.UpdateTime,
	}
}

type SportEventScoreListActionResult struct {
	core.ResultMessage
	EventTitle           string                    `json:"eventTitle"`
	SportEventScoreList  []SportEventScoreListItem `json:"sportEventScoreList"`
	SportEventScoreCount int                       `json:"sportEventScoreCount"`
}

func sportEventScoreListRoute(router *gin.RouterGroup) {
	type ActionParam = SportEventScoreListActionParam
	type ActionResult = SportEventScoreListActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     pass_res.AdminOnly,
	}

	router.POST("sport_event_score_list", action.Handle(actionConfig, func(c *gin.Context) error {
		var param ActionParam
		var err = c.ShouldBindWith(&param, binding.JSON)
		if err != nil {
			err = fmt.Errorf("数据绑定错误，%w", err)
			logrus.Error(err)
			return err
		}

		if param.EventId <= 0 {
			err = core.ValidationError("比赛Id不能为空")
			return err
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

		var grade = athlete_grade.GetById(sportEvent.Grade).Name
		var gender = athlete_gender.GetById(sportEvent.Gender).Name
		var typ = sport_event_type.GetById(sportEvent.Type).Name
		var stage = sport_event_stage.GetById(sportEvent.Stage).Name
		var eventTitle = fmt.Sprintf("%s %s %s %s %s", grade, gender, typ, sportEvent.Name, stage)

		var sec = sport_domain.SportEventScoreTable()

		var sportEventScoreListItem = SportEventScoreListItem{}

		var criterionList = make([]exp.Expression, 0)

		param.Code = strings.TrimSpace(param.Code)
		if param.Code != "" {
			criterionList = append(criterionList, sec.Code.Eq(param.Code))
		}

		param.Name = strings.TrimSpace(param.Name)
		if param.Name != "" {
			criterionList = append(criterionList, sec.Name.Like("%"+param.Name+"%"))
		}

		var query = db.From(sec).
			Where(sec.SportEventId.Eq(param.EventId))

		var sportEventScoreCount int
		var sportEventScoreList = make([]SportEventScoreListItem, 0)

		err = task.Run(
			c.Request.Context(),
			func(ctx context.Context) error {
				var err error
				_, err = query.
					Select(goqu.COUNT(exp.Star())).
					Where(criterionList...).
					ScanVal(&sportEventScoreCount)
				if err != nil {
					return core.HandleError(err)
				}

				return nil
			},
			func(ctx context.Context) error {
				var err error

				var colMap = sportEventScoreListItem.ColMap()
				var colAliasList = core.GetColAliasList(colMap)

				var sort = param.GetSort(sportEventScoreListItem, colMap)

				var sportEventScoreIdList = make([]int64, 0)
				err = query.
					Select(sec.Id).
					Where(criterionList...).
					Order(sort).
					Offset(param.PageIndex() * param.PageSize()).
					Limit(param.PageSize()).
					ScanVals(&sportEventScoreIdList)
				if err != nil {
					return core.HandleError(fmt.Errorf("获取比赛得分Id列表发生错误，%w", err))
				}

				if len(sportEventScoreIdList) == 0 {
					sportEventScoreIdList = append(sportEventScoreIdList, 0)
				}

				err = query.
					Select(colAliasList...).
					Where(sec.Id.In(sportEventScoreIdList)).
					Order(sort).
					ScanStructs(&sportEventScoreList)
				if err != nil {
					return core.HandleError(fmt.Errorf("获取比赛得分列表发生错误，%w", err))
				}

				return nil
			},
		)
		if err != nil {
			return err
		}

		for index, _ := range sportEventScoreList {
			var item = &sportEventScoreList[index]
			item.Grade = athlete_grade.GetById(item.GradeId).Name
		}

		c.JSON(http.StatusOK, ActionResult{
			Success:              true,
			Message:              "success",
			EventTitle:           eventTitle,
			SportEventScoreCount: sportEventScoreCount,
			SportEventScoreList:  sportEventScoreList,
		})

		return nil
	}))
}
