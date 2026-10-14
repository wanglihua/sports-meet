package routeSite

import (
	"fmt"
	"net/http"

	"sport/core"
	"sport/domain/passRes"
	"sport/route/action"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/sirupsen/logrus"
)

type PingActionParam struct {
	Message string `json:"message"`
}

type PingActionResult struct {
	core.ResultMessage
}

func sitePingRoute(routerGroup *gin.RouterGroup) {
	type ActionParam = PingActionParam
	type ActionResult = PingActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     passRes.NoLoginRequired,
	}

	routerGroup.POST("ping", action.Handle(actionConfig, func(c *gin.Context) error {
		var param = ActionParam{}
		var err = c.ShouldBindWith(&param, binding.JSON)
		if err != nil {
			logrus.Error(err)
			return err
		}

		c.JSON(http.StatusOK, ActionResult{
			Success: true,
			Message: fmt.Sprintf("pong, %s", param.Message),
		})

		return nil
	}))
}
