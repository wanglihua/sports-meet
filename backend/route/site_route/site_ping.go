package site_route

import (
	"fmt"
	"net/http"

	"cube/core"
	"cube/domain/pass_res"
	"cube/route/action"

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

func sitePingRoute(router *gin.RouterGroup) {
	type ActionParam = PingActionParam
	type ActionResult = PingActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     pass_res.NoLoginRequired,
	}

	router.POST("ping", action.Handle(actionConfig, func(c *gin.Context) error {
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
