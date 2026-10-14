package routeAdminUser

import (
	"fmt"
	"net/http"

	"sport/core"
	"sport/domain/domainAuth"
	"sport/domain/passRes"
	"sport/route/action"
	"sport/service/auth/serviceAuth"

	"github.com/doug-martin/goqu/v9"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/sirupsen/logrus"
)

type AdminUserRemoveParam struct {
	UserId int64 `json:"userId"`
}

func (p *AdminUserRemoveParam) Validate() error {
	if p.UserId <= 0 {
		return fmt.Errorf("用户Id不能为空")
	}

	return nil
}

type AdminUserRemoveResult struct {
	core.ResultMessage
}

func adminUserRemoveRoute(routerGroup *gin.RouterGroup) {
	type ActionParam = AdminUserRemoveParam
	type ActionResult = AdminUserRemoveResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     passRes.AdminOnly,
	}

	routerGroup.POST("admin_user_remove", action.Handle(actionConfig, func(c *gin.Context) error {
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

		var userId = param.UserId

		var db = core.GetDb()

		var u = domainAuth.UserTable()

		// 获取 userId 对应的用户
		var userIdForCheck int64
		found, err := db.From(u).
			Where(u.Id.Eq(userId)).
			Select(u.Id).
			Limit(1).
			ScanVal(&userIdForCheck)
		if err != nil {
			err = fmt.Errorf("获取用户信息发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		if !found {
			return fmt.Errorf("指定的用户# %d 不存在", userId)
		}

		var au = domainAuth.AdminUserTable()

		// 获取该用户的对应管理员记录
		var adminUserId int64
		found, err = db.From(au).
			Where(au.UserId.Eq(userId)).
			Select(au.Id).
			Limit(1).
			ScanVal(&adminUserId)
		if err != nil {
			err = fmt.Errorf("获取管理员信息发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		if !found {
			return fmt.Errorf("指定的用户不是管理员，userId:%d", userId)
		}

		// 检查管理员数量，不能移除最后一个管理员
		var adminTotal int
		_, err = db.From(au).
			Select(goqu.COUNT(au.All())).
			ScanVal(&adminTotal)
		if err != nil {
			err = fmt.Errorf("统计管理员数量发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		if adminTotal <= 1 {
			return core.ValidationError("不能移除最后一个管理员，至少需要保留一个管理员")
		}

		// 做移除
		err = db.Delete(au, adminUserId)
		if err != nil {
			err = fmt.Errorf("移除管理员发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		authService.ClearAuthCache()

		c.JSON(http.StatusOK, ActionResult{
			Success: true,
			Message: "移除成功",
		})

		return nil
	}))
}
