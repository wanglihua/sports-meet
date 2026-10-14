package routeSportMeetAthlete

import (
	"fmt"
	"net/http"
	"strings"
	"unicode/utf8"

	"sport/core"
	"sport/domain/domainSport"
	"sport/domain/passRes"
	"sport/route/action"
	"sport/service/serviceSportMeet"

	"github.com/doug-martin/goqu/v9"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/sirupsen/logrus"
)

type SportMeetAthleteSaveActionParam struct {
	SportMeetAthleteDetailModel
}

func (p *SportMeetAthleteSaveActionParam) Validate() error {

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

	return nil
}

type SportMeetAthleteSaveActionResult struct {
	core.ResultMessage
	Id int64 `json:"id"`
}

func sportMeetAthleteSaveRoute(routerGroup *gin.RouterGroup) {
	type ActionParam = SportMeetAthleteSaveActionParam
	type ActionResult = SportMeetAthleteSaveActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     passRes.AdminOnly,
	}

	var sportMeetService = serviceSportMeet.GetSportMeetService()

	routerGroup.POST("sport_meet_athlete_save", action.Handle(actionConfig, func(c *gin.Context) error {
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

		var sma = domainSport.SportMeetAthleteTable()

		var idSaved = param.Id
		if param.Id <= 0 {
			var sportMeetAthleteId int64
			var found, err = db.From(sma).
				Select(sma.Id).
				Where(sma.Code.Eq(param.Code)).
				Limit(1).
				ScanVal(&sportMeetAthleteId)

			if err != nil {
				err = fmt.Errorf("新增时判断运动员号码是否重复发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			if found {
				return fmt.Errorf("指定的运动员号码 %s 已经存在", param.Name)
			}

			idSaved, err = db.Save(sma, core.Record{
				sma.SportMeetId: param.SportMeetId,
				sma.Grade:       param.Grade,
				sma.ClassNum:    param.ClassNum,
				sma.Gender:      param.Gender,
				sma.Code:        param.Code,
				sma.Name:        param.Name,
			})

			if err != nil {
				err = fmt.Errorf("运动员新增保存发生错误，%w", err)
				logrus.Error(err)
				return err
			}
		} else {
			var sportMeetAthlete domainSport.SportMeetAthleteEntity

			var found, err = db.From(sma).
				Select(goqu.Star()).
				Where(sma.Id.Eq(param.Id)).
				Limit(1).
				ScanStruct(&sportMeetAthlete)

			if err != nil {
				err = fmt.Errorf("按Id判断运动员是否存在发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			if !found {
				return fmt.Errorf("指定的运动员 %d 不存在", param.Id)
			}

			if sportMeetAthlete.SportMeetId != sportMeetId {
				err = fmt.Errorf("运动员#%d 不属于当前运动会#%d", param.Id, sportMeetId)
				logrus.Error(err)
				return err
			}

			found, err = db.From(sma).
				Select(sma.Id).
				Where(goqu.And(
					sma.Id.Neq(param.Id),
					sma.Code.Eq(param.Code),
				)).
				Limit(1).
				ScanStruct(&sportMeetAthlete)

			if err != nil {
				err = fmt.Errorf("更新时判断运动员号码是否重复发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			if found {
				return fmt.Errorf("指定的运动员 %s 已经存在", param.Name)
			}

			_, err = db.Update(sma, core.Record{
				sma.Id:          param.Id,
				sma.SportMeetId: param.SportMeetId,
				sma.Grade:       param.Grade,
				sma.ClassNum:    param.ClassNum,
				sma.Gender:      param.Gender,
				sma.Code:        param.Code,
				sma.Name:        param.Name,
			})

			if err != nil {
				err = fmt.Errorf("运动员更新保存发生错误，%w", err)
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
