package routeCommon

import (
	"fmt"
	"net/http"

	"sport/core"
	"sport/domain/passRes"
	"sport/route/action"
	"sport/service/auth/serviceAuth"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/sirupsen/logrus"
)

type CommonLogoutActionParam struct {
}

type CommonLogoutActionResult struct {
	core.ResultMessage
}

func commonLogoutRoute(routerGroup *gin.RouterGroup) {
	type ActionParam = CommonLogoutActionParam
	type ActionResult = CommonLogoutActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     passRes.NoLoginRequired,
	}

	routerGroup.POST("logout", action.Handle(actionConfig, func(c *gin.Context) error {
		var authService = serviceAuth.GetAuthService(c)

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
