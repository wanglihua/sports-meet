package routePassRes

import (
	"fmt"
	"net/http"

	"sport/core"
	"sport/domain/passRes"
	"sport/route/action"
	"sport/service/auth/servicePassRes"
	"sport/service/auth/servicePassResCate"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/sirupsen/logrus"
)

type PassResInitDataActionParam struct {
}

func (p *PassResInitDataActionParam) Validate() error {
	return nil
}

type PassResInitDataActionResult struct {
	core.ResultMessage
}

func passResInitDataRoute(routerGroup *gin.RouterGroup) {
	type ActionParam = PassResInitDataActionParam
	type ActionResult = PassResInitDataActionResult

	var passResService = servicePassRes.GetPassResService()
	var passResCateService = servicePassResCate.GetPassResCateService()

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     passRes.AdminOnly,
	}

	routerGroup.POST("pass_res_init_data", action.Handle(actionConfig, func(c *gin.Context) error {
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

		err = passResCateService.InitData()
		if err != nil {
			err = fmt.Errorf("初始化权限资源类别数据发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		err = passResService.InitData()
		if err != nil {
			err = fmt.Errorf("初始化权限资源数据发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		c.JSON(http.StatusOK, ActionResult{
			Success: true,
			Message: "数据初始化成功",
		})

		return nil
	}))
}
