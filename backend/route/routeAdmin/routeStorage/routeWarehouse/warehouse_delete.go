package routeWarehouse

import (
	"fmt"
	"net/http"

	"sport/core"
	"sport/domain/domainStorage"
	"sport/domain/passRes"
	"sport/route/action"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/sirupsen/logrus"
)

type WarehouseDeleteActionParam struct {
	IdList []int64 `json:"idList"`
}

func (p *WarehouseDeleteActionParam) Validate() error {
	if len(p.IdList) == 0 {
		return fmt.Errorf("请选择要删除的仓库")
	}
	return nil
}

type WarehouseDeleteActionResult struct {
	core.ResultMessage
}

func warehouseDeleteRoute(routerGroup *gin.RouterGroup) {
	type ActionParam = WarehouseDeleteActionParam
	type ActionResult = WarehouseDeleteActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     passRes.Warehouse,
	}

	routerGroup.POST("warehouse_delete", action.Handle(actionConfig, func(c *gin.Context) error {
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

		var wh = domainStorage.WarehouseTable()

		err = db.BatchDelete(wh, wh.Id.In(param.IdList))
		if err != nil {
			err = fmt.Errorf("批量删除仓库发生错误，%w", err)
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
