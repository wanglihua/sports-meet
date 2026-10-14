package routeSite

import (
	"fmt"
	"net/http"
	"strings"

	"sport/core"

	"github.com/dchest/captcha"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/sirupsen/logrus"
)

type SiteCaptchaVerifyActionParam struct {
	Id   string `json:"id"`
	Code string `json:"code"`
}

func (p *SiteCaptchaVerifyActionParam) Validate() error {
	captchaId := p.Id
	if strings.TrimSpace(captchaId) == "" {
		return fmt.Errorf("参数错误，id不能为空")
	}

	captchaCode := p.Code
	if strings.TrimSpace(captchaCode) == "" {
		return fmt.Errorf("参数错误，code不能为空")
	}

	return nil
}

func siteCaptchaVerifyRoute(routerGroup *gin.RouterGroup) {
	type ActionParam = SiteCaptchaVerifyActionParam

	routerGroup.POST("captcha_verify", func(c *gin.Context) {
		core.ErrorHandle(c, func() error {
			var param = ActionParam{}
			var err = c.ShouldBindWith(&param, binding.JSON)
			if err != nil {
				logrus.Error(err)
				return err
			}

			err = param.Validate()
			if err != nil {
				return core.ValidationError(fmt.Sprint(err))
			}

			captchaId := param.Id
			captchaCode := param.Code
			if captcha.VerifyString(captchaId, captchaCode) == false {
				return core.ValidationError("验证码验证错误")
			}

			c.JSON(http.StatusOK, core.ResultMessage{
				Success: true,
				Message: "验证码验证成功",
			})

			return nil
		})
	})
}
