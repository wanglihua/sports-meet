package routeCommon

import (
	"fmt"
	"net/http"
	"strings"

	"sport/core"
	"sport/domain/passRes"
	"sport/route/action"
	"sport/service/auth/serviceAuth"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/sirupsen/logrus"
)

type CommonLoginActionParam struct {
	LoginName string `json:"loginName"`
	Password  string `json:"password"`
}

func (p *CommonLoginActionParam) Validate() error {
	p.LoginName = strings.TrimSpace(p.LoginName)
	p.Password = strings.TrimSpace(p.Password)

	if p.LoginName == "" {
		return fmt.Errorf("登录名不能为空")
	}

	if p.Password == "" {
		return fmt.Errorf("密码不能为空")
	}

	return nil
}

type CommonLoginActionResult struct {
	core.ResultMessage
}

func commonLoginRoute(routerGroup *gin.RouterGroup) {
	type ActionParam = CommonLoginActionParam
	type ActionResult = CommonLoginActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     passRes.NoLoginRequired,
	}

	routerGroup.POST("login", action.Handle(actionConfig, func(c *gin.Context) error {
		var authService = serviceAuth.GetAuthService(c)

		var param = ActionParam{}
		var err = c.ShouldBindWith(&param, binding.JSON)
		if err != nil {
			err = fmt.Errorf("数据绑定错误，%w", err)
			logrus.Error(err)
			return err
		}

		err = param.Validate()
		if err != nil {
			return core.ValidationError(fmt.Sprint(err))
		}

		err = authService.Login(param.LoginName, param.Password)
		if err != nil {
			logrus.Error(err)
			return err
		}

		c.JSON(http.StatusOK, ActionResult{
			Success: true,
			Message: "登录成功",
		})

		return nil
	}))
}
