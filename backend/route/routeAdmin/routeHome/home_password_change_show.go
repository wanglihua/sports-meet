package routeHome

import (
	"fmt"
	"net/http"

	"sport/core"
	"sport/domain/domainAuth"
	"sport/domain/passRes"
	"sport/route/action"
	"sport/service/auth/serviceAuth"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/sirupsen/logrus"
)

type HomePasswordChangeShowParam struct {
}

type HomePasswordChangeShowResult struct {
	core.ResultMessage
	LoginName string `json:"loginName"`
	UserName  string `json:"userName"`
}

func homePasswordChangeShowRoute(routerGroup *gin.RouterGroup) {
	type ActionParam = HomePasswordChangeShowParam
	type ActionResult = HomePasswordChangeShowResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     passRes.LoginRequired,
	}

	routerGroup.POST("password_change_show", action.Handle(actionConfig, func(c *gin.Context) error {
		var authService = serviceAuth.GetAuthService(c)

		var param = ActionParam{}
		var err = c.ShouldBindWith(&param, binding.JSON)
		if err != nil {
			err = fmt.Errorf("数据绑定错误，%w", err)
			logrus.Error(err)
			return err
		}

		var loginUserId = authService.GetLoginUserId()
		var db = core.GetDb()
		var u = domainAuth.UserTable()
		var loginUser domainAuth.UserEntity
		has, err := db.GetById(u, loginUserId, &loginUser)
		if err != nil {
			err = fmt.Errorf("获取用户数据，发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		if !has {
			err = fmt.Errorf("指定的用户#%d 不存在", loginUserId)
			logrus.Error(err)
			return err
		}

		c.JSON(http.StatusOK, ActionResult{
			Success:   true,
			Message:   "success",
			LoginName: loginUser.LoginName,
			UserName:  loginUser.UserName,
		})

		return nil
	}))
}
