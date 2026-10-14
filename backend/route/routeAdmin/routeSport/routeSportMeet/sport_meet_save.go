package routeSportMeet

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
	"github.com/sirupsen/logrus"
)

type SportMeetSaveActionParam struct {
	SportMeetDetailModel
}

func (p *SportMeetSaveActionParam) Validate() error {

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

type SportMeetSaveActionResult struct {
	core.ResultMessage
	Id int64 `json:"id"`
}

func sportMeetSaveRoute(routerGroup *gin.RouterGroup) {
	type ActionParam = SportMeetSaveActionParam
	type ActionResult = SportMeetSaveActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     passRes.AdminOnly,
	}

	routerGroup.POST("sport_meet_save", action.Handle(actionConfig, func(c *gin.Context) error {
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

		var sm = domainSport.SportMeetTable()

		var idSaved = param.Id
		if param.Id <= 0 {
			var sportMeetId int64
			var found, err = db.From(sm).
				Select(sm.Id).
				Where(sm.Name.Eq(param.Name)).
				Limit(1).
				ScanVal(&sportMeetId)

			if err != nil {
				err = fmt.Errorf("新增时判断运动会名称是否重复发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			if found {
				return fmt.Errorf("指定的运动会 %s 已经存在", param.Name)
			}

			idSaved, err = db.Save(sm, core.Record{
				sm.Name:    param.Name,
				sm.Current: param.Current,
			})

			if err != nil {
				err = fmt.Errorf("运动会新增保存发生错误，%w", err)
				logrus.Error(err)
				return err
			}
		} else {
			var sportMeetId int64

			var found, err = db.From(sm).
				Select(sm.Id).
				Where(sm.Id.Eq(param.Id)).
				Limit(1).
				ScanVal(&sportMeetId)

			if err != nil {
				err = fmt.Errorf("按Id判断运动会是否存在发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			if !found {
				return fmt.Errorf("指定的运动会 %d 不存在", param.Id)
			}

			found, err = db.From(sm).
				Select(sm.Id).
				Where(goqu.And(
					sm.Id.Neq(param.Id),
					sm.Name.Eq(param.Name),
				)).
				Limit(1).
				ScanVal(&sportMeetId)

			if err != nil {
				err = fmt.Errorf("更新时判断运动会名称是否重复发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			if found {
				return fmt.Errorf("指定的运动会 %s 已经存在", param.Name)
			}

			_, err = db.Update(sm, core.Record{
				sm.Id:      param.Id,
				sm.Name:    param.Name,
				sm.Current: param.Current,
			})

			if err != nil {
				err = fmt.Errorf("运动会更新保存发生错误，%w", err)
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
