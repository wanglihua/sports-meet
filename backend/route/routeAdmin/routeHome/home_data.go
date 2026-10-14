package routeHome

import (
	"fmt"
	"net/http"

	"sport/config"
	"sport/core"
	"sport/domain/passRes"
	"sport/route/action"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/sirupsen/logrus"
)

type HomeDataActionParam struct {
}

type HomeDataActionResult struct {
	core.ResultMessage
	AppVersion string `json:"appVersion"`
}

func homeDataRoute(routerGroup *gin.RouterGroup) {
	type ActionParam = HomeDataActionParam
	type ActionResult = HomeDataActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     passRes.LoginRequired,
	}

	routerGroup.POST("home_data", action.Handle(actionConfig, func(c *gin.Context) error {
		var param = ActionParam{}
		var err = c.ShouldBindWith(&param, binding.JSON)
		if err != nil {
			err = fmt.Errorf("数据绑定错误，%w", err)
			logrus.Error(err)
			return err
		}

		var appVersion = config.AppVersion

		c.JSON(http.StatusOK, ActionResult{
			Success:    true,
			Message:    "success",
			AppVersion: appVersion,
		})

		return nil
	}))
}
