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

	NeedLogin    bool           `json:"needLogin"`
	LoginName    string         `json:"loginName"`
	UserName     string         `json:"userName"`
	MessageTopic string         `json:"messageTopic"`
	Menu         map[string]any `json:"menu"`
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

		var menuMap = map[string]any{
			"storage":          pass_res.GetStoragePassResList(),
			"storageWarehouse": pass_res.Warehouse,

			"auth":             pass_res.AdminOnly,
			"authUser":         pass_res.AdminOnly,
			"authGroup":        pass_res.AdminOnly,
			"authPassRes":      pass_res.AdminOnly,
			"authAdminUser":    pass_res.AdminOnly,
			"authUserLoginLog": pass_res.AdminOnly,

			"system":    pass_res.AdminOnly,
			"systemJob": pass_res.AdminOnly,
		}

		for key, val := range menuMap {
			var passResList = make([]int64, 0)
			var boolVal = false

			switch val.(type) {
			case int64:
				// passResList = append(passResList, val.(int64))
				passResList = []int64{val.(int64)}
			case []int64:
				// passResList = append(passResList, val.([]int64)...)
				passResList = val.([]int64)
			case bool:
				boolVal = val.(bool)
			}

			if len(passResList) > 0 {
				hasPassRes, err := authService.UserHasPassRes(loginUserId, passResList...)
				if err != nil {
					err = fmt.Errorf("判断权限发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				menuMap[key] = hasPassRes
			} else {
				menuMap[key] = boolVal
			}
		}

		c.JSON(http.StatusOK, ActionResult{
			Success:      true,
			Message:      "success",
			NeedLogin:    !isLogin,
			LoginName:    loginName,
			UserName:     userName,
			MessageTopic: messageTopic,
			Menu:         menuMap,
		})

		return nil
	}))
}
