package routeJob

import (
	"fmt"
	"net/http"

	"sport/core"
	"sport/domain/passRes"
	"sport/route/action"
	"sport/service/serviceMqtt"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/sirupsen/logrus"
)

type JobDataActionParam struct {
}

type JobDataActionResult struct {
	core.ResultMessage
	JobStatusTopic string `json:"jobStatusTopic"`
}

func jobDataRoute(routerGroup *gin.RouterGroup) {
	type ActionParam = JobDataActionParam
	type ActionResult = JobDataActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     passRes.AdminOnly,
	}

	var mqttService = serviceMqtt.GetMqttService()

	routerGroup.POST("job_data", action.Handle(actionConfig, func(c *gin.Context) error {
		var param = ActionParam{}
		var err = c.ShouldBindWith(&param, binding.JSON)
		if err != nil {
			err = fmt.Errorf("数据绑定错误，%w", err)
			logrus.Error(err)
			return err
		}

		var jobStatusTopic = mqttService.GetJobStatusTopic()

		c.JSON(http.StatusOK, ActionResult{
			Success:        true,
			Message:        "success",
			JobStatusTopic: jobStatusTopic,
		})

		return nil
	}))
}
