package job_route

import (
	"fmt"
	"net/http"

	"cube/core"
	"cube/domain/pass_res"
	"cube/route/action"
	"cube/service/mqtt_service"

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

func jobDataRoute(router *gin.RouterGroup) {
	type ActionParam = JobDataActionParam
	type ActionResult = JobDataActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     pass_res.AdminOnly,
	}

	var mqttService = mqtt_service.GetMqttService()

	router.POST("job_data", action.Handle(actionConfig, func(c *gin.Context) error {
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
