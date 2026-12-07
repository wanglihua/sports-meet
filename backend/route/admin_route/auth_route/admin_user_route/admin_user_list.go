package admin_user_route

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"cube/core"
	"cube/core/task"
	"cube/domain/auth_domain"
	"cube/domain/pass_res"
	"cube/route/action"

	"github.com/doug-martin/goqu/v9"
	"github.com/doug-martin/goqu/v9/exp"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/sirupsen/logrus"
)

type AdminUserListActionParam struct {
	core.ListParam
	LoginName string `json:"loginName"`
	UserName  string `json:"userName"`
	Status    int    `json:"status"`
}

type AdminUserListActionResult struct {
	core.ResultMessage
	AdminUserList  []AdminUserListItem `json:"adminUserList"`
	AdminUserTotal int                 `json:"adminUserTotal"`
}

type AdminUserListItem struct {
	Id         int           `db:"id" json:"id"`                  // id 主键
	UserId     int           `db:"user_id" json:"userId"`         // 系统用户
	LoginName  string        `db:"login_name" json:"loginName"`   // 登录名
	UserName   string        `db:"user_name" json:"userName"`     // 用户名
	CreateTime core.DateTime `db:"create_time" json:"createTime"` // 添加时间
}

func (p *AdminUserListItem) ColMap() map[string]exp.IdentifierExpression {
	var au = auth_domain.AdminUserTable()
	var u = auth_domain.UserTable()
	return map[string]exp.IdentifierExpression{
		"id":          au.Id,
		"user_id":     au.UserId,
		"login_name":  u.LoginName,
		"user_name":   u.UserName,
		"create_time": au.CreateTime,
	}
}

func adminUserListRoute(router *gin.RouterGroup) {
	type ActionParam = AdminUserListActionParam
	type ActionResult = AdminUserListActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     pass_res.AdminOnly,
	}

	router.POST("admin_user_list", action.Handle(actionConfig, func(c *gin.Context) error {
		var param = ActionParam{}
		var err = c.ShouldBindWith(&param, binding.JSON)
		if err != nil {
			err = fmt.Errorf("数据绑定错误，%w", err)
			logrus.Error(err)
			return err
		}

		var db = core.GetDb()

		var au = auth_domain.AdminUserTable()
		var u = auth_domain.UserTable()
		var adminUserListItem = AdminUserListItem{}

		var criterionList = make([]exp.Expression, 0)

		param.LoginName = strings.TrimSpace(param.LoginName)
		if param.LoginName != "" {
			criterionList = append(criterionList, u.LoginName.Like("%"+param.LoginName+"%"))
		}

		param.UserName = strings.TrimSpace(param.UserName)
		if param.UserName != "" {
			criterionList = append(criterionList, u.UserName.Like("%"+param.UserName+"%"))
		}

		if param.Status != 0 {
			criterionList = append(criterionList, u.Status.Eq(param.Status))
		}

		var query = db.From(au).Join(u, goqu.On(au.UserId.Eq(u.Id)))

		var adminUserTotal int
		var adminUserList = make([]AdminUserListItem, 0)

		task.Run(
			c.Request.Context(),
			func(ctx context.Context) error {
				_, err = query.
					Select(goqu.COUNT(au.All())).
					Where(criterionList...).
					ScanVal(&adminUserTotal)
				if err != nil {
					return core.HandleError(err)
				}

				return nil
			},
			func(ctx context.Context) error {
				var colMap = adminUserListItem.ColMap()
				var colAliasList = core.GetColAliasList(colMap)

				var sort = param.GetSort(adminUserListItem, colMap)

				err = query.
					Select(colAliasList...).
					Where(criterionList...).
					Order(sort).
					Offset(param.PageIndex() * param.PageSize()).
					Limit(param.PageSize()).
					ScanStructs(&adminUserList)
				if err != nil {
					return core.HandleError(err)
				}

				return nil
			},
		)

		c.JSON(http.StatusOK, ActionResult{
			Success:        true,
			Message:        "success",
			AdminUserTotal: adminUserTotal,
			AdminUserList:  adminUserList,
		})

		return nil
	}))
}
