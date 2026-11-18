package user_route

import (
	"fmt"
	"net/http"
	"strings"

	"cube/core"
	"cube/domain/auth_domain"
	"cube/domain/auth_domain/user_status"
	"cube/domain/pass_res"
	"cube/route/action"

	"github.com/doug-martin/goqu/v9"
	"github.com/doug-martin/goqu/v9/exp"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/sirupsen/logrus"
)

type UserListActionParam struct {
	core.ListParam
	LoginName string `json:"loginName"`
	UserName  string `json:"userName"`
	Status    int32  `json:"status"`
}

type UserListItem struct {
	Id            int64         `db:"id" json:"id"`
	LoginName     string        `db:"login_name" json:"loginName"`
	UserName      string        `db:"user_name" json:"userName"`
	LastLoginTime core.DateTime `db:"last_login_time" json:"lastLoginTime"`
	Status        int32         `db:"status" json:"status"`
	StatusName    string        `db:"-" json:"statusName"`
	StatusTag     string        `db:"-" json:"statusTag"`
	CreateTime    core.DateTime `db:"create_time" json:"createTime"`
	UpdateTime    core.DateTime `db:"update_time" json:"updateTime"`
}

func (p *UserListItem) ColMap() map[string]exp.IdentifierExpression {
	var u = auth_domain.UserTable()
	return map[string]exp.IdentifierExpression{
		"id":              u.Id,
		"login_name":      u.LoginName,
		"user_name":       u.UserName,
		"last_login_time": u.LastLoginTime,
		"status":          u.Status,
		"create_time":     u.CreateTime,
		"update_time":     u.UpdateTime,
	}
}

type UserListActionResult struct {
	core.ResultMessage
	UserList  []UserListItem `json:"userList"`
	UserCount int            `json:"userCount"`
}

func userListRoute(router *gin.RouterGroup) {
	type ActionParam = UserListActionParam
	type ActionResult = UserListActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     pass_res.AdminOnly,
	}

	router.POST("user_list", action.Handle(actionConfig, func(c *gin.Context) error {
		var param ActionParam
		var err = c.ShouldBindWith(&param, binding.JSON)
		if err != nil {
			err = fmt.Errorf("数据绑定错误，%w", err)
			logrus.Error(err)
			return err
		}

		var db = core.GetDb()

		var u = auth_domain.UserTable()
		var userListItem = UserListItem{}

		var colMap = userListItem.ColMap()
		var colAliasList = core.GetColAliasList(colMap)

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

		var query = db.From(u)

		var userCount int
		_, err = query.
			Select(goqu.COUNT(exp.Star())).
			Where(criterionList...).
			ScanVal(&userCount)
		if err != nil {
			logrus.Error(err)
			return err
		}

		var sort = param.GetSort(userListItem, colMap)

		var userList = make([]UserListItem, 0)
		err = query.
			Select(colAliasList...).
			Where(criterionList...).
			Order(sort).
			ScanStructs(&userList)
		if err != nil {
			err = fmt.Errorf("获取用户列表发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		for index := range userList {
			var user = &userList[index]
			var status = user_status.GetById(user.Status)

			user.StatusName = status.Name
			user.StatusTag = status.Tag
		}

		c.JSON(http.StatusOK, ActionResult{
			Success:   true,
			Message:   "success",
			UserCount: userCount,
			UserList:  userList,
		})

		return nil
	}))
}
