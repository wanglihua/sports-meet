package routeAdminUser

import (
	"fmt"
	"net/http"
	"strings"

	"sport/core"
	"sport/domain/domainAuth"
	"sport/domain/passRes"
	"sport/route/action"
	"sport/service/auth/serviceAuth"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/sirupsen/logrus"
)

type AdminUserAddParam struct {
	LoginName string `json:"loginName"`
}

func (p *AdminUserAddParam) Validate() error {
	if strings.TrimSpace(p.LoginName) == "" {
		return fmt.Errorf("登录名不能为空")
	}

	return nil
}

type AdminUserAddResult struct {
	core.ResultMessage
}

func adminUserAddRoute(routerGroup *gin.RouterGroup) {
	type ActionParam = AdminUserAddParam
	type ActionResult = AdminUserAddResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     passRes.AdminOnly,
	}

	routerGroup.POST("admin_user_add", action.Handle(actionConfig, func(c *gin.Context) error {
		var authService = serviceAuth.GetAuthService(c)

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

		var loginName = strings.TrimSpace(param.LoginName)

		var db = core.GetDb()

		var u = domainAuth.UserTable()

		// 获取 loginName 对应的用户
		var userId int64
		found, err := db.From(u).
			Where(u.LoginName.Eq(loginName)).
			Select(u.Id).
			Limit(1).
			ScanVal(&userId)
		if err != nil {
			err = fmt.Errorf("获取用户信息发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		if !found {
			return core.ValidationError(fmt.Sprintf("指定的登录名 %s 不存在", loginName))
		}

		var au = domainAuth.AdminUserTable()

		// 检查该用户是否已经是管理员
		var adminUserId int64
		found, err = db.From(au).
			Where(au.UserId.Eq(userId)).
			Select(au.Id).
			Limit(1).
			ScanVal(&adminUserId)
		if err != nil {
			err = fmt.Errorf("判断用户是否为管理员发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		if found {
			return core.ValidationError(fmt.Sprintf("指定的用户 %s 已经是管理员", loginName))
		}

		// 将该用户添加为管理员
		_, err = db.SaveNoUpdateTime(au, core.Record{
			au.UserId: userId,
		})

		if err != nil {
			err = fmt.Errorf("添加管理员发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		authService.ClearAuthCache()

		c.JSON(http.StatusOK, ActionResult{
			Success: true,
			Message: "添加成功",
		})

		return nil
	}))
}
