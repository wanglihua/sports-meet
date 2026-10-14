package routeSportEvent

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

	return nil
}

type SportEventSaveActionResult struct {
	core.ResultMessage
	Id int64 `json:"id"`
}

func sportEventSaveRoute(routerGroup *gin.RouterGroup) {
	type ActionParam = SportEventSaveActionParam
	type ActionResult = SportEventSaveActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     passRes.AdminOnly,
	}

	var sportMeetService = serviceSportMeet.GetSportMeetService()

	routerGroup.POST("sport_event_save", action.Handle(actionConfig, func(c *gin.Context) error {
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

		var se = domainSport.SportEventTable()

		var idSaved = param.Id
		if param.Id <= 0 {
			var sportEventId int64
			var found, err = db.From(se).
				Select(se.Id).
				Where(se.Name.Eq(param.Name)).
				Limit(1).
				ScanVal(&sportEventId)

			if err != nil {
				err = fmt.Errorf("新增时判断比赛名称是否重复发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			if found {
				return fmt.Errorf("指定的比赛 %s 已经存在", param.Name)
			}

			idSaved, err = db.Save(se, core.Record{
				se.SportMeetId: param.SportMeetId,
				se.Name:        param.Name,
				se.Grade:       param.Grade,
				se.Gender:      param.Gender,
				se.Type:        param.Type,
				se.OrderNum:    param.OrderNum,
			})

			if err != nil {
				err = fmt.Errorf("比赛新增保存发生错误，%w", err)
				logrus.Error(err)
				return err
			}
		} else {
			var sportEvent domainSport.SportEventEntity

			var found, err = db.From(se).
				Select(se.Id).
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

			found, err = db.From(se).
				Select(se.Id).
				Where(goqu.And(
					se.Id.Neq(param.Id),
					se.Name.Eq(param.Name),
				)).
				Limit(1).
				ScanStruct(&sportEvent)

			if err != nil {
				err = fmt.Errorf("更新时判断比赛名称是否重复发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			if found {
				return fmt.Errorf("指定的比赛 %s 已经存在", param.Name)
			}

			_, err = db.Update(se, core.Record{
				se.Id:          param.Id,
				se.SportMeetId: param.SportMeetId,
				se.Name:        param.Name,
				se.Grade:       param.Grade,
				se.Gender:      param.Gender,
				se.Type:        param.Type,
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
