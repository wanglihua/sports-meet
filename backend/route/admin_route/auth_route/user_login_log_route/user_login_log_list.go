package user_login_log_route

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

type UserLoginLogListActionParam struct {
	core.ListParam
	LoginName string `json:"loginName"`
	UserName  string `json:"userName"`
}

type UserLoginLogListItem struct {
	Id         int64         `db:"id" json:"id"`
	LoginName  string        `db:"login_name" json:"loginName"`
	UserName   string        `db:"user_name" json:"userName"`
	IpAddress  string        `db:"ip_address" json:"ipAddress"`
	UserAgent  string        `db:"user_agent" json:"userAgent"`
	CreateTime core.DateTime `db:"create_time" json:"createTime"`
}

func (p *UserLoginLogListItem) ColMap() map[string]exp.IdentifierExpression {
	var ll = auth_domain.UserLoginLogTable()
	var u = auth_domain.UserTable()
	return map[string]exp.IdentifierExpression{
		"id":          ll.Id,
		"login_name":  u.LoginName,
		"user_name":   u.UserName,
		"ip_address":  ll.IpAddress,
		"user_agent":  ll.UserAgent,
		"create_time": ll.CreateTime,
	}
}

type UserLoginLogListActionResult struct {
	core.ResultMessage
	UserLoginLogList  []UserLoginLogListItem `json:"userLoginLogList"`
	UserLoginLogCount int                    `json:"userLoginLogCount"`
}

func userLoginLogListRoute(router *gin.RouterGroup) {
	type ActionParam = UserLoginLogListActionParam
	type ActionResult = UserLoginLogListActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     pass_res.AdminOnly,
	}

	router.POST("user_login_log_list", action.Handle(actionConfig, func(c *gin.Context) error {
		var param ActionParam
		var err = c.ShouldBindWith(&param, binding.JSON)
		if err != nil {
			err = fmt.Errorf("数据绑定错误，%w", err)
			logrus.Error(err)
			return err
		}

		var db = core.GetDb()

		var ll = auth_domain.UserLoginLogTable()
		var u = auth_domain.UserTable()

		var userLoginLogListItem = UserLoginLogListItem{}

		var criterionList = make([]exp.Expression, 0)

		param.LoginName = strings.TrimSpace(param.LoginName)
		if param.LoginName != "" {
			criterionList = append(criterionList, u.LoginName.Like("%"+param.LoginName+"%"))
		}

		var query = db.From(ll).
			InnerJoin(u, goqu.On(ll.UserId.Eq(u.Id)))

		var userLoginLogCount int
		var userLoginLogList = make([]UserLoginLogListItem, 0)

		err = task.Run(
			c.Request.Context(),
			func(ctx context.Context) error {
				var err error
				_, err = query.
					Select(goqu.COUNT(exp.Star())).
					Where(criterionList...).
					ScanVal(&userLoginLogCount)
				if err != nil {
					return core.HandleError(err)
				}

				return nil
			},
			func(ctx context.Context) error {
				var err error

				var colMap = userLoginLogListItem.ColMap()
				var colAliasList = core.GetColAliasList(colMap)

				var sort = param.GetSort(userLoginLogListItem, colMap)

				var userLoginLogIdList = make([]int64, 0)
				err = query.
					Select(ll.Id).
					Where(criterionList...).
					Order(sort).
					Offset(param.PageIndex() * param.PageSize()).
					Limit(param.PageSize()).
					ScanVals(&userLoginLogIdList)
				if err != nil {
					return core.HandleError(fmt.Errorf("获取用户登录日志Id列表发生错误，%w", err))
				}

				if len(userLoginLogIdList) == 0 {
					userLoginLogIdList = append(userLoginLogIdList, 0)
				}

				err = query.
					Select(colAliasList...).
					Where(ll.Id.In(userLoginLogIdList)).
					Order(sort).
					ScanStructs(&userLoginLogList)
				if err != nil {
					return core.HandleError(fmt.Errorf("获取用户登录日志列表发生错误，%w", err))
				}

				return nil
			},
		)
		if err != nil {
			return err
		}

		c.JSON(http.StatusOK, ActionResult{
			Success:           true,
			Message:           "success",
			UserLoginLogCount: userLoginLogCount,
			UserLoginLogList:  userLoginLogList,
		})

		return nil
	}))
}
