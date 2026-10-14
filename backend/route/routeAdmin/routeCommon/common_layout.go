package routeCommon

import (
	"fmt"
	"net/http"

	"sport/core"
	"sport/domain/domainAuth"
	"sport/domain/passRes"
	"sport/route/action"
	"sport/service/auth/serviceAuth"
	"sport/service/serviceMqtt"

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

func commonLayoutRoute(routerGroup *gin.RouterGroup) {
	type ActionParam = CommonLayoutActionParam
	type ActionResult = CommonLayoutActionResult

	var db = core.GetDb()
	var mqttService = serviceMqtt.GetMqttService()

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     passRes.NoLoginRequired,
	}

	routerGroup.POST("layout", action.Handle(actionConfig, func(c *gin.Context) error {
		var authService = serviceAuth.GetAuthService(c)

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

			var user = domainAuth.UserEntity{}

			var u = domainAuth.UserTable()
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
			"storage":          passRes.GetStoragePassResList(),
			"storageWarehouse": passRes.Warehouse,

			"auth":             passRes.AdminOnly,
			"authUser":         passRes.AdminOnly,
			"authGroup":        passRes.AdminOnly,
			"authPassRes":      passRes.AdminOnly,
			"authAdminUser":    passRes.AdminOnly,
			"authUserLoginLog": passRes.AdminOnly,

			"system":    passRes.AdminOnly,
			"systemJob": passRes.AdminOnly,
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
