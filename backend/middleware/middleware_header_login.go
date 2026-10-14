package middleware

import (
	"sport/core"
	"sport/service/auth/serviceAuth"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func HeaderLoginForRouteTest() gin.HandlerFunc {
	return func(c *gin.Context) {
		core.ErrorHandle(c, func() error {
			var authService = serviceAuth.GetAuthService(c)

			var loginName = c.GetHeader("loginName")
			if loginName != "" {
				var password = c.GetHeader("password")

				var err = authService.LoginForRouteTest(loginName, password)
				if err != nil {
					logrus.Error(err)
					return err
				}
			}

			c.Next()

			return nil
		})
	}
}
