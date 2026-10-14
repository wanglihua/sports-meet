package routeGroup

import (
	"fmt"
	"net/http"

	"sport/core"
	"sport/domain/domainAuth"
	"sport/domain/passRes"
	"sport/route/action"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/sirupsen/logrus"
)

type GroupDeleteActionParam struct {
	IdList []int64 `json:"idList"`
}

func (p *GroupDeleteActionParam) Validate() error {
	if len(p.IdList) == 0 {
		return fmt.Errorf("请选择要删除的群组")
	}
	return nil
}

type GroupDeleteActionResult struct {
	core.ResultMessage
}

func groupDeleteRoute(routerGroup *gin.RouterGroup) {
	type ActionParam = GroupDeleteActionParam
	type ActionResult = GroupDeleteActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     passRes.AdminOnly,
	}

	routerGroup.POST("group_delete", action.Handle(actionConfig, func(c *gin.Context) error {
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

		var g = domainAuth.GroupTable()

		err = db.BatchDelete(g, g.Id.In(param.IdList))
		if err != nil {
			err = fmt.Errorf("批量删除群组发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		c.JSON(http.StatusOK, ActionResult{
			Success: true,
			Message: "删除成功",
		})

		return nil
	}))
}
