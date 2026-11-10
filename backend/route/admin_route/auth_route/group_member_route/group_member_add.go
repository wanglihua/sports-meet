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

type GroupMemberAddActionParam struct {
	GroupId int64 `json:"groupId"`
	UserId  int64 `json:"userId"`
}

func (p *GroupMemberAddActionParam) Validate() error {
	if p.GroupId <= 0 {
		return fmt.Errorf("群组Id不能为空")
	}

	if p.UserId <= 0 {
		return fmt.Errorf("用户Id不能为空")
	}

	return nil
}

type GroupMemberAddActionResult struct {
	core.ResultMessage
}

func groupMemberAddRoute(routerGroupMember *gin.RouterGroup) {
	type ActionParam = GroupMemberAddActionParam
	type ActionResult = GroupMemberAddActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     pass_res.AdminOnly,
	}

	routerGroupMember.POST("group_member_add", action.Handle(actionConfig, func(c *gin.Context) error {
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

		var groupId = param.GroupId
		var userId = param.UserId

		var db = core.GetDb()

		var g = auth_domain.GroupTable()
		var u = auth_domain.UserTable()

		var group auth_domain.GroupEntity
		found, err := db.GetById(g, groupId, &group)
		if err != nil {
			return fmt.Errorf("获取群组信息发生错误，%w", err)
		}

		if !found {
			return core.ValidationError(fmt.Sprintf("指定的群组#%d 不存在", groupId))
		}

		var user auth_domain.UserEntity
		found, err = db.GetById(u, userId, &user)
		if err != nil {
			return fmt.Errorf("获取用户信息发生错误，%w", err)
		}

		if !found {
			return core.ValidationError(fmt.Sprintf("指定的用户#%d 不存在", userId))
		}

		var gm = auth_domain.GroupMemberTable()

		var groupMemberId int64
		found, err = db.From(gm).
			Select(gm.Id).
			Where(goqu.And(
				gm.GroupId.Eq(groupId),
				gm.UserId.Eq(userId),
			)).
			Limit(1).
			ScanVal(&groupMemberId)

		if err != nil {
			err = fmt.Errorf("判断群组成员是否存在发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		if found {
			return core.ValidationError(fmt.Sprintf("指定的群组成员已经存在，groupId:%d, userId:%d", groupId, userId))
		}

		_, err = db.SaveNoUpdateTime(gm, core.Record{
			gm.GroupId: param.GroupId,
			gm.UserId:  param.UserId,
		})

		if err != nil {
			err = fmt.Errorf("添加群组成员发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		authService.ClearAuthCache()

		c.JSON(http.StatusOK, ActionResult{
			Success: true,
			Message: "加入群组成功",
		})

		return nil
	}))
}
