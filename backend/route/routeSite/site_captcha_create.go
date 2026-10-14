package routeSite

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"net/http"

	"sport/core"

	"github.com/dchest/captcha"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type SiteCaptchaCreateActionResult struct {
	core.ResultMessage
	Id    string `json:"id"`
	Image string `json:"image"`
}

func siteCaptchaCreateRoute(routerGroup *gin.RouterGroup) {
	type ActionResult = SiteCaptchaCreateActionResult

	routerGroup.POST("captcha_create", func(c *gin.Context) {
		core.ErrorHandle(c, func() error {
			// length := captcha.DefaultLen
			length := 4
			captchaId := captcha.NewLen(length)

			var content bytes.Buffer
			err := captcha.WriteImage(&content, captchaId, 110, 40)
			if err != nil {
				logrus.Error(err)
				return err
			}

			var imageBase64 = base64.StdEncoding.EncodeToString(content.Bytes())

			c.JSON(http.StatusOK, ActionResult{
				Success: true,
				Message: "success",
				Id:      captchaId,
				Image:   fmt.Sprintf("data:image/png;base64,%s", imageBase64),
			})

			return nil
		})
	})
}
