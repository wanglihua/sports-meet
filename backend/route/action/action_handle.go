package action

import (
	"fmt"
	"math/rand"
	"net/http"
	"runtime/debug"
	"time"

	"cube/config"
	"cube/core"
	"cube/domain/pass_res"
	"cube/service/auth/auth_service"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type Config struct {
	Transaction bool
	PassRes     int64
}

func Handle(cfg *Config, fn func(c *gin.Context) error) gin.HandlerFunc {
	var authService = auth_service.GetAuthService()

	return func(c *gin.Context) {
		// 有gzip.Gzip middleware放在 middleware_site后面时，可能是zip流被截断
		// 同样的 panic 错误处理，放在这里可以，放在middleware_site里面却不能提示错误，只是能记录错误日志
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

				c.JSON(http.StatusOK, core.ResultMessage{
					Success: false,
					Message: fmt.Sprintf("系统出现错误#%s，请联系管理员！详细：%s", errorCode, errorDesc),
				})

				c.Abort() // 必须调用
			}
		}()

		var transaction = false
		var pr = pass_res.NoLoginRequired

		if cfg != nil {
			transaction = cfg.Transaction
			pr = cfg.PassRes
		}

		core.ErrorHandle(c, func() error {
			var needCheckPassRes = true
			if pr == pass_res.NoLoginRequired {
				needCheckPassRes = false
			}

			var loginUserId = authService.GetLoginUserId(c)
			if pr == pass_res.LoginRequired && loginUserId > 0 {
				needCheckPassRes = false
			}

			if needCheckPassRes {
				if loginUserId <= 0 {
					return core.ValidationError("用户当前没有登录")
				}

				if pr == pass_res.AdminOnly {
					var isAdmin, err = authService.IsAdmin(loginUserId)
					if err != nil {
						return core.HandleError(err)
					}

					if isAdmin == false {
						return core.ValidationError("用户当前没有管理权限")
					}
				}

				hasPassRes, err := authService.HasPassRes(c, pr)
				if err != nil {
					err = fmt.Errorf("判断用户权限是发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				if hasPassRes == false {
					return core.ValidationError("用户当前没有对应权限")
				}
			}

			if transaction == false {
				return fn(c)
			}

			return core.Transaction(func() error {
				return fn(c)
			})
		})
	}
}
