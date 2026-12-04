package common_route

import (
	"fmt"
	"net/http"

	"cube/core"
	"cube/domain/auth_domain"
	"cube/domain/pass_res"
	"cube/route/action"
	"cube/service/auth/auth_service"
	"cube/service/mqtt_service"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/sirupsen/logrus"
)

type CommonLayoutActionParam struct {
}

type CommonLayoutActionResult struct {
	core.ResultMessage

	NeedLogin    bool   `json:"needLogin"`
	LoginName    string `json:"loginName"`
	UserName     string `json:"userName"`
	MessageTopic string `json:"messageTopic"`
	IsAdmin      bool   `json:"is_admin"`
}

func commonLayoutRoute(router *gin.RouterGroup) {
	type ActionParam = CommonLayoutActionParam
	type ActionResult = CommonLayoutActionResult

	var db = core.GetDb()
	var mqttService = mqtt_service.GetMqttService()

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     pass_res.NoLoginRequired,
	}

	router.POST("layout", action.Handle(actionConfig, func(c *gin.Context) error {
		var authService = auth_service.GetAuthService(c)

		var param = ActionParam{}
		var err = c.ShouldBindWith(&param, binding.JSON)
		if err != nil {
			err = fmt.Errorf("数据绑定错误，%w", err)
			logrus.Error(err)
			return err
		}

		var isLogin = authService.IsLogin()

		var loginName = ""
		var userName = ""
		var messageTopic = ""

		if isLogin {
			var userId = authService.GetLoginUserId()

			var user = auth_domain.UserEntity{}

			var u = auth_domain.UserTable()
			found, err := db.GetById(u, userId, &user)
			if err != nil {
				logrus.Error(err)
				return err
			}

			if !found {
				return core.ValidationError(fmt.Sprintf("指定的用户 #%d 不存在", userId))
			}

			loginName = user.LoginName
			userName = user.UserName
			messageTopic = mqttService.GetMessageTopic(userId)
		}

		// menu
		var loginUserId = authService.GetLoginUserId()
		isAdmin, err := authService.IsAdmin(loginUserId)
		if err != nil {
			return core.HandleError(err)
		}

		c.JSON(http.StatusOK, ActionResult{
			Success:      true,
			Message:      "success",
			NeedLogin:    !isLogin,
			LoginName:    loginName,
			UserName:     userName,
			MessageTopic: messageTopic,
			IsAdmin:      isAdmin,
		})

		return nil
	}))
}
