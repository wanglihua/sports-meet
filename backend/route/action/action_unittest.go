package action

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"time"

	"cube/core"
	"cube/domain/auth_domain"
	"cube/middleware"
	"cube/server"
	"cube/service/auth/password_service"

	"github.com/gin-gonic/gin"
)

type TestOption struct {
	Method             string
	RequestContentType string
	LoginName          string
	Password           string
	NoUserLogin        bool
}

func Test[TActionParam any, TActionResult any](prepareFn func(engine *gin.Engine) error, actionUrl string, option TestOption, actionParam TActionParam, actionResult *TActionResult) error {

	var passwordService = password_service.GetPasswordService()

	gin.SetMode(gin.TestMode)

	var engine = server.CreateGinEngine()
	engine.Use(middleware.HeaderLoginForRouteTest())

	// 在这里注册路由和初始化数据库等等
	var err = prepareFn(engine)
	if err != nil {
		return err
	}

	option.Method = strings.TrimSpace(strings.ToUpper(option.Method))
	if option.Method == "" {
		option.Method = "POST"
	}

	option.RequestContentType = strings.TrimSpace(option.RequestContentType)
	if option.RequestContentType == "" {
		option.RequestContentType = "application/json"
	}

	option.LoginName = strings.TrimSpace(option.LoginName)
	option.Password = strings.TrimSpace(option.Password)

	if option.NoUserLogin == false && strings.TrimSpace(option.LoginName) == "" {
		const adminUserPassword = "111111"

		option.LoginName = "admin"
		option.Password = adminUserPassword

		// 确保上面指定的管员账户存在
		{
			const adminUserId = 1

			var db = core.GetDb()

			var u = auth_domain.UserTable()

			var user auth_domain.UserEntity
			has, err := db.GetById(u, adminUserId, &user)
			if err != nil {
				return err
			}

			if !has {
				// 这个不能用 TRUNCATE TABLE tbl_user CASCADE; 如果 prepareFn()中有数据初始化，而且还跟 tbl_user 有外键关联关系，那初始化的数据会被清除
				// 而且这个用户生成的必须放在 prepareFn() 后面，因为 prepareFn() 中数据初始化时可能会调用

				var salt = passwordService.GenerateSalt()
				var passwordEncrypt = passwordService.Encrypt(adminUserPassword, salt)
				var userStatus = auth_domain.UserStatus{}

				_, err = db.Save(u, core.Record{
					u.Id:            adminUserId,
					u.LoginName:     "admin",
					u.UserName:      "管理员",
					u.Password:      passwordEncrypt,
					u.Salt:          salt,
					u.LastLoginTime: time.Now(),
					u.Status:        userStatus.Enabled().Id,
				})

				if err != nil {
					return err
				}

				var au = auth_domain.AdminUserTable()
				_, err = db.SaveNoUpdateTime(au, core.Record{
					au.Id:     adminUserId,
					au.UserId: adminUserId,
				})

				if err != nil {
					return err
				}
			}
		}
	}

	// 发送 http 请求
	{
		jsonBody, err := json.Marshal(actionParam)
		if err != nil {
			return err
		}

		var requestBody = bytes.NewBuffer(jsonBody)
		request, _ := http.NewRequest(option.Method, actionUrl, requestBody)
		request.Header.Set("Content-Type", option.RequestContentType)

		if option.NoUserLogin == false {
			request.Header.Set("loginName", option.LoginName)
			request.Header.Set("password", option.Password)
		}

		recorder := httptest.NewRecorder()
		engine.ServeHTTP(recorder, request)

		if recorder.Code != 200 {
			return fmt.Errorf("http status code is %d", recorder.Code)
		}

		err = json.Unmarshal(recorder.Body.Bytes(), actionResult)
		if err != nil {
			return err
		}
	}

	return nil
}
