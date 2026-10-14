package routeUser

import (
	"fmt"
	"net/http"
	"strings"
	"unicode/utf8"

	"sport/core"
	"sport/domain/domainAuth"
	"sport/domain/passRes"
	"sport/route/action"
	"sport/service/auth/servicePassword"
	"sport/service/auth/serviceUser"

	"github.com/doug-martin/goqu/v9"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/sirupsen/logrus"
)

type UserSaveActionParam struct {
	UserDetailModel
}

func (p *UserSaveActionParam) Validate() error {

	// LoginName
	p.LoginName = strings.TrimSpace(p.LoginName)

	if p.LoginName == "" {
		return fmt.Errorf("登录名不能为空")
	}

	if utf8.RuneCountInString(p.LoginName) > 128 {
		return fmt.Errorf("登录名称不能超过128个字符")
	}

	// UserName
	p.UserName = strings.TrimSpace(p.UserName)

	if p.UserName == "" {
		return fmt.Errorf("用户名不能为空")
	}

	if utf8.RuneCountInString(p.UserName) > 128 {
		return fmt.Errorf("用户名称不能超过128个字符")
	}

	// Password
	p.Password = strings.TrimSpace(p.Password)

	if p.Id <= 0 {
		if p.Password == "" {
			return fmt.Errorf("密码不能为空")
		}
	}

	if p.Password != "" {
		if utf8.RuneCountInString(p.Password) < 6 {
			return fmt.Errorf("密码不能少于6个字符")
		}

		if utf8.RuneCountInString(p.Password) > 20 {
			return fmt.Errorf("密码不能超过20个字符")
		}

		if p.Password != p.PasswordAgain {
			return fmt.Errorf("密码和密码重输不一致")
		}
	}

	// Status
	var us = domainAuth.UserStatus{}
	var status = us.GetById(p.Status)
	if status.Id == us.None().Id {
		return fmt.Errorf("状态不能为空")
	}

	return nil
}

type UserSaveActionResult struct {
	core.ResultMessage
	Id int64 `json:"id"`
}

func userSaveRoute(routerGroup *gin.RouterGroup) {
	type ActionParam = UserSaveActionParam
	type ActionResult = UserSaveActionResult

	var passwordService = servicePassword.GetPasswordService()
	var userService = serviceUser.GetUserService()

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     passRes.AdminOnly,
	}

	routerGroup.POST("user_save", action.Handle(actionConfig, func(c *gin.Context) error {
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

		var db = core.GetDb()

		var u = domainAuth.UserTable()

		var idSaved = param.Id
		if param.Id <= 0 {
			var userId int64
			var found, err = db.From(u).
				Select(u.Id).
				Where(u.LoginName.Eq(param.LoginName)).
				Limit(1).
				ScanVal(&userId)

			if err != nil {
				err = fmt.Errorf("新增时判断用户名称是否重复发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			if found {
				return fmt.Errorf("指定的用户登录名 %s 已经存在", param.LoginName)
			}

			var salt = passwordService.GenerateSalt()
			var password = passwordService.Encrypt(param.Password, salt)

			idSaved, err = db.Save(u, core.Record{
				u.LoginName:     param.LoginName,
				u.UserName:      param.UserName,
				u.Password:      password,
				u.Salt:          salt,
				u.LastLoginTime: userService.GetDefaultLastLoginTime(),
				u.Status:        param.Status,
			})

			if err != nil {
				err = fmt.Errorf("用户新增保存发生错误，%w", err)
				logrus.Error(err)
				return err
			}
		} else {
			var userId int64

			var found, err = db.From(u).
				Select(u.Id).
				Where(u.Id.Eq(param.Id)).
				Limit(1).
				ScanVal(&userId)

			if err != nil {
				err = fmt.Errorf("按Id判断用户是否存在发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			if !found {
				return fmt.Errorf("指定的用户 %d 不存在", param.Id)
			}

			found, err = db.From(u).
				Select(u.Id).
				Where(goqu.And(
					u.Id.Neq(param.Id),
					u.LoginName.Eq(param.LoginName),
				)).
				Limit(1).
				ScanVal(&userId)

			if err != nil {
				err = fmt.Errorf("更新时判断用户名称是否重复发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			if found {
				return fmt.Errorf("指定的用户登录名 %s 已经存在", param.LoginName)
			}

			var updateValues = core.Record{
				u.Id:        param.Id,
				u.LoginName: param.LoginName,
				u.UserName:  param.UserName,
				u.Status:    param.Status,
			}

			if param.Password != "" {
				var salt = passwordService.GenerateSalt()
				var password = passwordService.Encrypt(param.Password, salt)

				updateValues[u.Password] = password
				updateValues[u.Salt] = salt
			}

			_, err = db.Update(u, updateValues)

			if err != nil {
				err = fmt.Errorf("用户更新保存发生错误，%w", err)
				logrus.Error(err)
				return err
			}
		}

		c.JSON(http.StatusOK, ActionResult{
			Success: true,
			Message: "保存成功",
			Id:      idSaved,
		})

		return nil
	}))
}
