package core

import (
	"fmt"
	"math/rand"
	"net/http"
	"runtime/debug"
	"time"

	"cube/config"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func ErrorHandle(c *gin.Context, f func() error) {
	var err = f()

	if err != nil {
		errorDesc := fmt.Sprint(err)

		if IsValidationError(err) {
			c.JSON(http.StatusOK, ResultMessage{
				Success: false,
				Message: errorDesc,
			})
			c.Abort()
			return
		}

		// 按时间生成一个错误代码，方便日志中查找对应错误
		// 2006-01-02 15:04:05
		errorCode := time.Now().Format("02150405") + fmt.Sprintf("%02d", rand.Intn(999))

		// 写入系统日志
		logrus.Errorf("error code: %s", errorCode)
		logrus.Errorf("error message: %s", errorDesc)
		logrus.Errorf("request url: %s", c.Request.RequestURI)
		logrus.Error(string(debug.Stack()))

		if config.AppRelease() == false {
			println(errorCode)
			println(errorDesc)
			println(string(debug.Stack()))
		}

		c.JSON(http.StatusOK, ResultMessage{
			Success: false,
			Message: fmt.Sprintf("系统出现错误#%s，请联系管理员！详细：%s", errorCode, errorDesc),
		})
		c.Abort()
	}
}
