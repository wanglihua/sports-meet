package home_route

import (
	"fmt"
	"net/http"
	"strings"
	"unicode/utf8"

	"cube/core"
	"cube/domain/auth_domain"
	"cube/domain/pass_res"
	"cube/route/action"
	"cube/service/auth/auth_service"
	"cube/service/auth/password_service"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/sirupsen/logrus"
)

type HomePasswordChangeSaveParam struct {
	OldPassword   string `json:"oldPassword"`
	Password      string `json:"password"`
	PasswordAgain string `json:"passwordAgain"`
}

func (p *HomePasswordChangeSaveParam) Validate() error {
	// OldPassword
	p.OldPassword = strings.TrimSpace(p.OldPassword)

	if p.OldPassword == "" {
		return fmt.Errorf("原密码不能为空")
	}

	if utf8.RuneCountInString(p.OldPassword) < 6 {
		return fmt.Errorf("原密码不能少于6个字符")
	}

	if utf8.RuneCountInString(p.OldPassword) > 20 {
		return fmt.Errorf("原密码不能超过20个字符")
	}

	// Password
	p.Password = strings.TrimSpace(p.Password)

	if p.Password == "" {
		return fmt.Errorf("密码不能为空")
	}

	if utf8.RuneCountInString(p.Password) < 6 {
		return fmt.Errorf("密码不能少于6个字符")
	}

	if utf8.RuneCountInString(p.Password) > 20 {
		return fmt.Errorf("密码不能超过20个字符")
	}

	// PasswordAgain
	p.PasswordAgain = strings.TrimSpace(p.PasswordAgain)
	if p.Password != p.PasswordAgain {
		return fmt.Errorf("密码和密码重输不一致")
	}

	return nil
}

type HomePasswordChangeSaveResult struct {
	core.ResultMessage
}

func homePasswordChangeSaveRoute(router *gin.RouterGroup) {
	type ActionParam = HomePasswordChangeSaveParam
	type ActionResult = HomePasswordChangeSaveResult

	var passwordService = password_service.GetPasswordService()

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     pass_res.LoginRequired,
	}

	router.POST("password_change_save", action.Handle(actionConfig, func(c *gin.Context) error {
		var authService = auth_service.GetAuthService(c)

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

		var loginUserId = authService.GetLoginUserId()
		var db = core.GetDb()

		var u = auth_domain.UserTable()
		var loginUser auth_domain.UserEntity
		has, err := db.GetById(u, loginUserId, &loginUser)
		if err != nil {
			err = fmt.Errorf("获取用户数据，发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		if !has {
			err = fmt.Errorf("指定的用户#%d 不存在", loginUserId)
			logrus.Error(err)
			return err
		}

		if loginUser.Password != passwordService.Encrypt(param.OldPassword, loginUser.Salt) {
			return core.ValidationError("原密码不正确")
		}

		var salt = passwordService.GenerateSalt()
		var password = passwordService.Encrypt(param.Password, salt)

		_, err = db.Update(u, core.Record{
			u.Id:       loginUserId,
			u.Password: password,
			u.Salt:     salt,
		})

		if err != nil {
			err = fmt.Errorf("修改密码保存发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		c.JSON(http.StatusOK, ActionResult{
			Success: true,
			Message: "密码修改成功",
		})

		return nil
	}))
}
