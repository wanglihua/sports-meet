package middleware

import (
	"errors"
	"fmt"
	"math/rand"
	"net/http"
	"runtime/debug"
	"time"

	"cube/config"
	"cube/core"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

// Site 这是一个全局的中间件
// 这个 中间件 是 所有中间件里面最先执行的
// 在这里 处理 异常和日志等等的公共的事务
func Site() gin.HandlerFunc {
	return func(c *gin.Context) {
		// logrus.Debug("middleware site begin")

		// 中间件 Site 是最先执行的，这里的 defer 就是最后执行的
		// 应该就能捕获网站的所有错误
		defer func() {
			if err := recover(); err != nil {
				var errorDesc = fmt.Sprint(err)

				if core.IsValidationError(err) {
					c.JSON(http.StatusOK, core.ResultMessage{
						Success: false,
						Message: errorDesc,
					})
					c.Abort() // 必须调用
					return
				}

				// 按时间生成一个错误代码，方便日志中查找对应错误
				// 2006-01-02 15:04:05
				errorCode := time.Now().Format("02150405") + fmt.Sprintf("%02d", rand.Intn(999))

				// 写入系统日志
				logrus.Errorf("error code: %s", errorCode)
				logrus.Errorf("error message: %s", errorDesc)
				logrus.Error(string(debug.Stack()))

				if config.AppRelease() == false {
					fmt.Println(errorCode)
					fmt.Println(errorDesc)
					fmt.Println(string(debug.Stack()))
				}

				// 这个好像不能发送给客户端
				c.JSON(http.StatusOK, core.ResultMessage{
					Success: false,
					Message: fmt.Sprintf("系统出现错误#%s，请联系管理员！详细：%s", errorCode, errorDesc),
				})

				c.Abort() // 必须调用
			}
		}()

		var timeBegin time.Time

		if len(c.Errors) > 0 {
			var errs = make([]error, 0)

			for _, eStr := range c.Errors.Errors() {
				var e = fmt.Errorf("%s", eStr)
				errs = append(errs, e)
				logrus.Error(e)
			}

			var err = errors.Join(errs...)
			var errorDesc = fmt.Sprint(err)

			// 按时间生成一个错误代码，方便日志中查找对应错误
			// 2006-01-02 15:04:05
			errorCode := time.Now().Format("02150405") + fmt.Sprintf("%02d", rand.Intn(999))

			// 写入系统日志
			logrus.Errorf("error code: %s", errorCode)
			logrus.Errorf("error message: %s", errorDesc)
			logrus.Error(string(debug.Stack()))

			if config.AppRelease() == false {
				fmt.Println(errorCode)
				fmt.Println(errorDesc)
				fmt.Println(string(debug.Stack()))
			}

			c.JSON(http.StatusOK, core.ResultMessage{
				Success: false,
				Message: fmt.Sprintf("处理请求出现错误#%s，请联系管理员！详细：%s", errorCode, errorDesc),
			})

			c.Abort()

			return
		}

		if config.AppRelease() == false {
			timeBegin = time.Now()

			fmt.Print("\n\n\n\n")
			fmt.Println("---------------------------------------------------------------------------------------------------------------------------------------------------")
			fmt.Printf("Begin %s \n\n", c.Request.RequestURI)
		}

		c.Next()

		if config.AppRelease() == false {
			var timeDiff = time.Since(timeBegin).Seconds()

			fmt.Printf("\nEnd   %s ", c.Request.RequestURI)
			fmt.Printf("\nTotal Time: %.3f \n", timeDiff)
			fmt.Println("===================================================================================================================================================")
		}

		// logrus.Debug("middleware site end")
	}
}
