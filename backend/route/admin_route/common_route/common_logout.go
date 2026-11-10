package common_route

import (
	"fmt"
	"net/http"

	"cube/core"
	"cube/domain/pass_res"
	"cube/route/action"
	"cube/service/auth/auth_service"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/sirupsen/logrus"
)

type CommonLogoutActionParam struct {
}

type CommonLogoutActionResult struct {
	core.ResultMessage
}

func commonLogoutRoute(router *gin.RouterGroup) {
	type ActionParam = CommonLogoutActionParam
	type ActionResult = CommonLogoutActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     pass_res.NoLoginRequired,
	}

	router.POST("logout", action.Handle(actionConfig, func(c *gin.Context) error {
		var authService = auth_service.GetAuthService(c)

		var param = ActionParam{}
		var err = c.ShouldBindWith(&param, binding.JSON)
		if err != nil {
			err = fmt.Errorf("数据绑定错误，%w", err)
			logrus.Error(err)
			return err
		}

		err = authService.Logout()
		if err != nil {
			logrus.Error(err)
			return err
		}

		c.JSON(http.StatusOK, ActionResult{
			Success: true,
			Message: "退出登录成功",
		})

		return nil
	}))
}
