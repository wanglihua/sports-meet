package group_member_route

import (
	"fmt"
	"net/http"

	"cube/core"
	"cube/domain/auth_domain"
	"cube/domain/pass_res"
	"cube/route/action"
	"cube/service/auth/auth_service"

	"github.com/doug-martin/goqu/v9"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/sirupsen/logrus"
)

type GroupMemberRemoveActionParam struct {
	GroupId int64 `json:"groupId"`
	UserId  int64 `json:"userId"`
}

func (p *GroupMemberRemoveActionParam) Validate() error {
	if p.GroupId <= 0 {
		return fmt.Errorf("群组Id不能为空")
	}

	if p.UserId <= 0 {
		return fmt.Errorf("用户Id不能为空")
	}

	return nil
}

type GroupMemberRemoveActionResult struct {
	core.ResultMessage
}

func groupMemberRemoveRoute(routerGroupMember *gin.RouterGroup) {
	type ActionParam = GroupMemberRemoveActionParam
	type ActionResult = GroupMemberRemoveActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     pass_res.AdminOnly,
	}

	routerGroupMember.POST("group_member_remove", action.Handle(actionConfig, func(c *gin.Context) error {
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

		var db = core.GetDb()

		var gm = auth_domain.GroupMemberTable()

		var groupMemberId int64
		found, err := db.From(gm).
			Select(gm.Id).
			Where(goqu.And(
				gm.GroupId.Eq(param.GroupId),
				gm.UserId.Eq(param.UserId),
			)).
			Limit(1).
			ScanVal(&groupMemberId)

		if err != nil {
			err = fmt.Errorf("判断群组成员是否存在发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		if !found {
			return core.ValidationError(fmt.Sprintf("指定的群组成员不存在，groupId:%d, userId:%d", param.GroupId, param.UserId))
		}

		err = db.Delete(gm, groupMemberId)
		if err != nil {
			err = fmt.Errorf("移除群组成员发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		authService.ClearAuthCache()

		c.JSON(http.StatusOK, ActionResult{
			Success: true,
			Message: "退出群组成功",
		})

		return nil
	}))
}
