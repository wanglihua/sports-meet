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

type WarehouseDetailActionParam struct {
	Id int64 `json:"id"`
}

type WarehouseDetailActionResult struct {
	core.ResultMessage
	Warehouse  WarehouseDetailModel            `json:"warehouse"`
	StatusList []domainStorage.WarehouseStatus `json:"statusList"`
}

func warehouseDetailRoute(routerGroup *gin.RouterGroup) {
	type ActionParam = WarehouseDetailActionParam
	type ActionResult = WarehouseDetailActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     passRes.Warehouse,
	}

	routerGroup.POST("warehouse_detail", action.Handle(actionConfig, func(c *gin.Context) error {
		var param = ActionParam{}
		var err = c.ShouldBindWith(&param, binding.JSON)
		if err != nil {
			err = fmt.Errorf("数据绑定错误，%w", err)
			logrus.Error(err)
			return err
		}

		var db = core.GetDb()

		var wh = domainStorage.WarehouseTable()

		var ws = domainStorage.WarehouseStatus{}

		var warehouse domainStorage.WarehouseEntity
		if param.Id <= 0 {
			warehouse = domainStorage.WarehouseEntity{
				Id:          0,
				Code:        "",
				Name:        "",
				Description: "",
				Status:      ws.Enabled().Id,
			}
		} else {
			found, err := db.GetById(wh, param.Id, &warehouse)

			if err != nil {
				err = fmt.Errorf("按Id获取仓库发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			if !found {
				return fmt.Errorf("指定的仓库 #%d 不存在", param.Id)
			}
		}

		c.JSON(http.StatusOK, ActionResult{
			Success: true,
			Message: "success",
			Warehouse: WarehouseDetailModel{
				Id:          warehouse.Id,
				Code:        warehouse.Code,
				Name:        warehouse.Name,
				Description: warehouse.Description,
				Status:      warehouse.Status,
			},
			StatusList: ws.GetList(),
		})

		return nil
	}))
}
