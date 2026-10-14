package routeGroup

import (
	"fmt"
	"net/http"
	"strings"
	"unicode/utf8"

	"sport/core"
	"sport/domain/domainAuth"
	"sport/domain/passRes"
	"sport/route/action"

	"github.com/doug-martin/goqu/v9"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/sirupsen/logrus"
)

type GroupSaveActionParam struct {
	GroupDetailModel
}

func (p *GroupSaveActionParam) Validate() error {
	// Name
	p.Name = strings.TrimSpace(p.Name)

	if p.Name == "" {
		return fmt.Errorf("群组名称不能为空")
	}

	if utf8.RuneCountInString(p.Name) > 127 {
		return fmt.Errorf("群组名称不能超过127个字符")
	}

	// Description
	p.Description = strings.TrimSpace(p.Description)

	if utf8.RuneCountInString(p.Description) > 255 {
		return fmt.Errorf("群组描述不能超过255个字符")
	}

	return nil
}

type GroupSaveActionResult struct {
	core.ResultMessage
	Id int64 `json:"id"`
}

func groupSaveRoute(routerGroup *gin.RouterGroup) {
	type ActionParam = GroupSaveActionParam
	type ActionResult = GroupSaveActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     passRes.AdminOnly,
	}

	routerGroup.POST("group_save", action.Handle(actionConfig, func(c *gin.Context) error {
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

		var g = domainAuth.GroupTable()

		var idSaved = param.Id
		if param.Id <= 0 {
			var groupId int64
			var found, err = db.From(g).
				Select(g.Id).
				Where(g.Name.Eq(param.Name)).
				Limit(1).
				ScanVal(&groupId)

			if err != nil {
				err = fmt.Errorf("新增时判断群组名称是否重复发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			if found {
				return fmt.Errorf("指定的群组 %s 已经存在", param.Name)
			}

			idSaved, err = db.Save(g, core.Record{
				g.Name:        param.Name,
				g.Description: param.Description,
			})

			if err != nil {
				err = fmt.Errorf("群组新增保存发生错误，%w", err)
				logrus.Error(err)
				return err
			}
		} else {
			var groupId int64

			var found, err = db.From(g).
				Select(g.Id).
				Where(g.Id.Eq(param.Id)).
				Limit(1).
				ScanVal(&groupId)

			if err != nil {
				err = fmt.Errorf("按Id判断群组是否存在发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			if !found {
				return fmt.Errorf("指定的群组 %d 不存在", param.Id)
			}

			found, err = db.From(g).
				Select(g.Id).
				Where(goqu.And(
					g.Id.Neq(param.Id),
					g.Name.Eq(param.Name),
				)).
				Limit(1).
				ScanVal(&groupId)

			if err != nil {
				err = fmt.Errorf("更新时判断群组名称是否重复发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			if found {
				return fmt.Errorf("指定的群组 %s 已经存在", param.Name)
			}

			_, err = db.Update(g, core.Record{
				g.Id:          param.Id,
				g.Name:        param.Name,
				g.Description: param.Description,
			})

			if err != nil {
				err = fmt.Errorf("群组更新保存发生错误，%w", err)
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
