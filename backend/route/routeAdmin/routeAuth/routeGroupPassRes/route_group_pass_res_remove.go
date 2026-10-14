package routeGroupPassRes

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

type GroupPassResRemoveActionParam struct {
	GroupId   int64 `json:"groupId"`
	PassResId int64 `json:"passResId"`
}

func (p *GroupPassResRemoveActionParam) Validate() error {
	if p.GroupId <= 0 {
		return fmt.Errorf("群组Id不能为空")
	}

	if p.PassResId <= 0 {
		return fmt.Errorf("授权资源Id不能为空")
	}

	return nil
}

type GroupPassResRemoveActionResult struct {
	core.ResultMessage
}

func groupPassResRemoveRoute(routerGroup *gin.RouterGroup) {
	type ActionParam = GroupPassResRemoveActionParam
	type ActionResult = GroupPassResRemoveActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     passRes.AdminOnly,
	}

	routerGroup.POST("group_pass_res_remove", action.Handle(actionConfig, func(c *gin.Context) error {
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

		var db = core.GetDb()

		var gpr = domainAuth.GroupPassResTable()

		var groupPassResId int64
		found, err := db.From(gpr).
			Select(gpr.Id).
			Where(goqu.And(
				gpr.GroupId.Eq(param.GroupId),
				gpr.PassResId.Eq(param.PassResId),
			)).
			Limit(1).
			ScanVal(&groupPassResId)

		if err != nil {
			err = fmt.Errorf("判断群组资源授权是否存在发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		if !found {
			return core.ValidationError(fmt.Sprintf("指定的群组资源授权不存在，groupId:%d, passResId:%d", param.GroupId, param.PassResId))
		}

		err = db.Delete(gpr, groupPassResId)
		if err != nil {
			err = fmt.Errorf("移除群组资源授权发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		authService.ClearAuthCache()

		c.JSON(http.StatusOK, ActionResult{
			Success: true,
			Message: "权限资源取消授权成功",
		})

		return nil
	}))
}
