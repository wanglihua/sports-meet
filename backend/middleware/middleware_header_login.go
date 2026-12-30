package middleware

import (
	"cube/core"
	"cube/service/auth/auth_service"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func HeaderLoginForRouteTest() gin.HandlerFunc {
	var authService = auth_service.GetAuthService()

	return func(c *gin.Context) {
		core.ErrorHandle(c, func() error {
			var loginName = c.GetHeader("loginName")
			if loginName != "" {
				var password = c.GetHeader("password")

				var err = authService.LoginForRouteTest(c, loginName, password)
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
