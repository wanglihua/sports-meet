package group_pass_res_route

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

type GroupPassResAddActionParam struct {
	GroupId   int64 `json:"groupId"`
	PassResId int64 `json:"passResId"`
}

func (p *GroupPassResAddActionParam) Validate() error {
	if p.GroupId <= 0 {
		return fmt.Errorf("群组Id不能为空")
	}

	if p.PassResId <= 0 {
		return fmt.Errorf("授权资源Id不能为空")
	}

	return nil
}

type GroupPassResAddActionResult struct {
	core.ResultMessage
}

func groupPassResAddRoute(router *gin.RouterGroup) {
	type ActionParam = GroupPassResAddActionParam
	type ActionResult = GroupPassResAddActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     pass_res.AdminOnly,
	}

	router.POST("group_pass_res_add", action.Handle(actionConfig, func(c *gin.Context) error {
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
		var passResId = param.PassResId

		var db = core.GetDb()

		var g = auth_domain.GroupTable()
		var pr = auth_domain.PassResTable()

		var group auth_domain.GroupEntity
		found, err := db.GetById(g, groupId, &group)
		if err != nil {
			return fmt.Errorf("获取群组信息发生错误，%w", err)
		}

		if !found {
			return core.ValidationError(fmt.Sprintf("指定的群组#%d 不存在", groupId))
		}

		var res auth_domain.PassResEntity
		found, err = db.GetById(pr, passResId, &res)
		if err != nil {
			return fmt.Errorf("获取授权资源信息发生错误，%w", err)
		}

		if !found {
			return core.ValidationError(fmt.Sprintf("指定的授权资源#%d 不存在", passResId))
		}

		var gr = auth_domain.GroupPassResTable()

		var groupPassResId int64
		found, err = db.From(gr).
			Select(gr.Id).
			Where(goqu.And(
				gr.GroupId.Eq(groupId),
				gr.PassResId.Eq(passResId),
			)).
			Limit(1).
			ScanVal(&groupPassResId)

		if err != nil {
			err = fmt.Errorf("判断群组资源授权是否存在发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		if found {
			return core.ValidationError(fmt.Sprintf("指定的群组资源授权已经存在，groupId:%d, passResId:%d", groupId, passResId))
		}

		_, err = db.SaveNoUpdateTime(gr, core.Record{
			gr.GroupId:   param.GroupId,
			gr.PassResId: param.PassResId,
		})

		if err != nil {
			err = fmt.Errorf("添加群组资源授权发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		authService.ClearAuthCache()

		c.JSON(http.StatusOK, ActionResult{
			Success: true,
			Message: "权限资源添加授权成功",
		})

		return nil
	}))
}
