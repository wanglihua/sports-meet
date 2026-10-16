package routeSportEventScore

import (
	"fmt"
	"net/http"
	"strings"
	"unicode/utf8"

	"sport/core"
	"sport/domain/domainSport"
	"sport/domain/passRes"
	"sport/route/action"

	"github.com/doug-martin/goqu/v9"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/shopspring/decimal"
	"github.com/sirupsen/logrus"
)

type SportEventScoreSaveActionParam struct {
	SportEventScoreDetailModel
}

func (p *SportEventScoreSaveActionParam) Validate() error {

	// Code
	p.Code = strings.TrimSpace(p.Code)

	if p.Code == "" {
		return fmt.Errorf("号码不能为空")
	}

	if utf8.RuneCountInString(p.Code) > 255 {
		return fmt.Errorf("号码不能超过255个字符")
	}

	// Name
	p.Name = strings.TrimSpace(p.Name)

	if p.Name == "" {
		return fmt.Errorf("姓名不能为空")
	}

	if utf8.RuneCountInString(p.Name) > 255 {
		return fmt.Errorf("姓名不能超过255个字符")
	}

	// 班级
	if p.ClassNum <= 0 {
		return fmt.Errorf("班级不能为空")
	}

	// 成绩
	if p.Score.Compare(decimal.NewFromInt(0)) <= 0 {
		return fmt.Errorf("成绩不能为空")
	}

	return nil
}

type SportEventScoreSaveActionResult struct {
	core.ResultMessage
	Id int64 `json:"id"`
}

func sportEventScoreSaveRoute(routerGroup *gin.RouterGroup) {
	type ActionParam = SportEventScoreSaveActionParam
	type ActionResult = SportEventScoreSaveActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     passRes.AdminOnly,
	}

	routerGroup.POST("sport_event_score_save", action.Handle(actionConfig, func(c *gin.Context) error {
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

		var sec = domainSport.SportEventScoreTable()

		var idSaved = param.Id
		if param.Id <= 0 {
			var sportEventScoreId int64
			var found, err = db.From(sec).
				Select(sec.Id).
				Where(goqu.And(
					sec.SportEventId.Eq(param.SportEventId),
					sec.Code.Eq(param.Code)),
				).
				Limit(1).
				ScanVal(&sportEventScoreId)

			if err != nil {
				err = fmt.Errorf("新增时判断比赛得分名称是否重复发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			if found {
				return fmt.Errorf("指定的比赛得分 %s 已经存在", param.Code)
			}

			idSaved, err = db.Save(sec, core.Record{
				sec.SportMeetId:  param.SportMeetId,
				sec.SportEventId: param.SportEventId,
				sec.Code:         param.Code,
				sec.Grade:        param.Grade,
				sec.ClassNum:     param.ClassNum,
				sec.Gender:       param.Gender,
				sec.Name:         param.Name,
				sec.Score:        param.Score,
				sec.Rank:         0,
			})

			if err != nil {
				err = fmt.Errorf("比赛得分新增保存发生错误，%w", err)
				logrus.Error(err)
				return err
			}
		} else {
			var sportEventScoreId int64

			var found, err = db.From(sec).
				Select(sec.Id).
				Where(sec.Id.Eq(param.Id)).
				Limit(1).
				ScanVal(&sportEventScoreId)

			if err != nil {
				err = fmt.Errorf("按Id判断比赛得分是否存在发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			if !found {
				return fmt.Errorf("指定的比赛得分 %d 不存在", param.Id)
			}

			found, err = db.From(sec).
				Select(sec.Id).
				Where(goqu.And(
					sec.Id.Neq(param.Id),
					sec.SportEventId.Eq(param.SportEventId),
					sec.Code.Eq(param.Code),
				)).
				Limit(1).
				ScanVal(&sportEventScoreId)

			if err != nil {
				err = fmt.Errorf("更新时判断比赛得分名称是否重复发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			if found {
				return fmt.Errorf("指定的比赛得分 %s 已经存在", param.Code)
			}

			_, err = db.Update(sec, core.Record{
				sec.Id:           param.Id,
				sec.SportMeetId:  param.SportMeetId,
				sec.SportEventId: param.SportEventId,
				sec.Code:         param.Code,
				sec.Grade:        param.Grade,
				sec.ClassNum:     param.ClassNum,
				sec.Gender:       param.Gender,
				sec.Name:         param.Name,
				sec.Score:        param.Score,
			})

			if err != nil {
				err = fmt.Errorf("比赛得分更新保存发生错误，%w", err)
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
