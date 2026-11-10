package home_route

import (
	"fmt"
	"net/http"

	"cube/core"
	"cube/domain/auth_domain"
	"cube/domain/pass_res"
	"cube/route/action"
	"cube/service/auth/auth_service"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/sirupsen/logrus"
)

type HomePasswordChangeShowParam struct {
}

type HomePasswordChangeShowResult struct {
	core.ResultMessage
	LoginName string `json:"loginName"`
	UserName  string `json:"userName"`
}

func homePasswordChangeShowRoute(router *gin.RouterGroup) {
	type ActionParam = HomePasswordChangeShowParam
	type ActionResult = HomePasswordChangeShowResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     pass_res.LoginRequired,
	}

	router.POST("password_change_show", action.Handle(actionConfig, func(c *gin.Context) error {
		var authService = auth_service.GetAuthService(c)

		var param = ActionParam{}
		var err = c.ShouldBindWith(&param, binding.JSON)
		if err != nil {
			err = fmt.Errorf("数据绑定错误，%w", err)
			logrus.Error(err)
			return err
		}

		var loginUserId = authService.GetLoginUserId()
		var db = core.GetDb()
		var u = auth_domain.UserTable()
		var loginUser auth_domain.UserEntity
		has, err := db.GetById(u, loginUserId, &loginUser)
		if err != nil {
			err = fmt.Errorf("获取用户数据，发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		if !has {
			err = fmt.Errorf("指定的用户#%d 不存在", loginUserId)
			logrus.Error(err)
			return err
		}

		c.JSON(http.StatusOK, ActionResult{
			Success:   true,
			Message:   "success",
			LoginName: loginUser.LoginName,
			UserName:  loginUser.UserName,
		})

		return nil
	}))
}
