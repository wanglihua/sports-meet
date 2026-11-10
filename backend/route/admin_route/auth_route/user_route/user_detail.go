package user_route

import (
	"fmt"
	"net/http"

	"cube/core"
	"cube/domain/auth_domain"
	"cube/domain/pass_res"
	"cube/route/action"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/sirupsen/logrus"
)

type UserDetailActionParam struct {
	Id int64 `json:"id"`
}

type UserDetailActionResult struct {
	core.ResultMessage
	User       UserDetailModel         `json:"user"`
	StatusList []auth_domain.UserStatus `json:"statusList"`
}

func userDetailRoute(routerUser *gin.RouterGroup) {
	type ActionParam = UserDetailActionParam
	type ActionResult = UserDetailActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     pass_res.AdminOnly,
	}

	routerUser.POST("user_detail", action.Handle(actionConfig, func(c *gin.Context) error {
		var param = ActionParam{}
		var err = c.ShouldBindWith(&param, binding.JSON)
		if err != nil {
			err = fmt.Errorf("数据绑定错误，%w", err)
			logrus.Error(err)
			return err
		}

		var db = core.GetDb()
		var e = auth_domain.UserTable()

		var user auth_domain.UserEntity
		if param.Id <= 0 {
			var us = auth_domain.UserStatus{}
			user = auth_domain.UserEntity{
				Id:        0,
				LoginName: "",
				UserName:  "",
				Password:  "",
				Status:    us.Enabled().Id,
			}
		} else {
			found, err := db.GetById(e, param.Id, &user)

			if err != nil {
				err = fmt.Errorf("按Id获取用户发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			if !found {
				return fmt.Errorf("指定的用户 #%d 不存在", param.Id)
			}
		}

		var us = auth_domain.UserStatus{}
		var statusList = us.GetList()

		c.JSON(http.StatusOK, ActionResult{
			Success: true,
			Message: "success",
			User: UserDetailModel{
				Id:        user.Id,
				LoginName: user.LoginName,
				UserName:  user.UserName,
				Status:    user.Status,
			},
			StatusList: statusList,
		})

		return nil
	}))
}
