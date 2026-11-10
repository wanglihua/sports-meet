package group_route

import (
	"fmt"
	"net/http"

	"cube/core"
	"cube/domain/auth_domain"
	"cube/domain/pass_res"
	"cube/route/action"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/sirupsen/logrus"
)

type GroupDetailActionParam struct {
	Id int64 `json:"id"`
}

type GroupDetailActionResult struct {
	core.ResultMessage
	Group GroupDetailModel `json:"group"`
}

func groupDetailRoute(router *gin.RouterGroup) {
	type ActionParam = GroupDetailActionParam
	type ActionResult = GroupDetailActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     pass_res.AdminOnly,
	}

	router.POST("group_detail", action.Handle(actionConfig, func(c *gin.Context) error {
		var param = ActionParam{}
		var err = c.ShouldBindWith(&param, binding.JSON)
		if err != nil {
			err = fmt.Errorf("数据绑定错误，%w", err)
			logrus.Error(err)
			return err
		}

		var db = core.GetDb()
		var g = auth_domain.GroupTable()

		var group auth_domain.GroupEntity
		if param.Id <= 0 {
			group = auth_domain.GroupEntity{
				Id:          0,
				Name:        "",
				Description: "",
			}
		} else {
			found, err := db.GetById(g, param.Id, &group)

			if err != nil {
				err = fmt.Errorf("按Id获取群组发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			if !found {
				return fmt.Errorf("指定的群组 #%d 不存在", param.Id)
			}
		}

		c.JSON(http.StatusOK, ActionResult{
			Success: true,
			Message: "success",
			Group: GroupDetailModel{
				Id:          group.Id,
				Name:        group.Name,
				Description: group.Description,
			},
		})

		return nil
	}))
}
