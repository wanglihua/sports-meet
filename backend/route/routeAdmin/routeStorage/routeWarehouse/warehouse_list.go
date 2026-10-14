package routeWarehouse

import (
	"fmt"
	"net/http"
	"strings"

	"sport/core"
	"sport/domain/domainStorage"
	"sport/domain/passRes"
	"sport/route/action"

	"github.com/doug-martin/goqu/v9"
	"github.com/doug-martin/goqu/v9/exp"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/sirupsen/logrus"
)

type WarehouseListActionParam struct {
	core.ListParam
	Name string `json:"name"`
}

type WarehouseListItem struct {
	Id          int64         `db:"id" json:"id"`
	Code        string        `db:"code" json:"code"`
	Name        string        `db:"name" json:"name"`
	Description string        `db:"description" json:"description"`
	Status      int32         `db:"status" json:"status"`
	StatusName  string        `db:"-" json:"statusName"`
	StatusTag   string        `db:"-" json:"statusTag"`
	CreateTime  core.DateTime `db:"create_time" json:"createTime"`
	UpdateTime  core.DateTime `db:"update_time" json:"updateTime"`
}

func (p *WarehouseListItem) ColMap() map[string]exp.IdentifierExpression {
	var wh = domainStorage.WarehouseTable()
	return map[string]exp.IdentifierExpression{
		"id":          wh.Id,
		"code":        wh.Code,
		"name":        wh.Name,
		"description": wh.Description,
		"status":      wh.Status,
		"create_time": wh.CreateTime,
		"update_time": wh.UpdateTime,
	}
}

type WarehouseListActionResult struct {
	core.ResultMessage
	WarehouseList  []WarehouseListItem `json:"warehouseList"`
	WarehouseCount int                 `json:"warehouseCount"`
}

func warehouseListRoute(routerGroup *gin.RouterGroup) {
	type ActionParam = WarehouseListActionParam
	type ActionResult = WarehouseListActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     passRes.Warehouse,
	}

	routerGroup.POST("warehouse_list", action.Handle(actionConfig, func(c *gin.Context) error {
		var param ActionParam
		var err = c.ShouldBindWith(&param, binding.JSON)
		if err != nil {
			err = fmt.Errorf("数据绑定错误，%w", err)
			logrus.Error(err)
			return err
		}

		var db = core.GetDb()

		var wh = domainStorage.WarehouseTable()

		var warehouseListItem = WarehouseListItem{}

		var colMap = warehouseListItem.ColMap()
		var colAliasList = core.GetColAliasList(colMap)

		var criterionList = make([]exp.Expression, 0)

		param.Name = strings.TrimSpace(param.Name)
		if param.Name != "" {
			criterionList = append(criterionList, wh.Name.Like("%"+param.Name+"%"))
		}

		var query = db.From(wh)

		var warehouseCount int
		_, err = query.
			Select(goqu.COUNT(exp.Star())).
			Where(criterionList...).
			ScanVal(&warehouseCount)
		if err != nil {
			logrus.Error(err)
			return err
		}

		var sort = param.GetSort(warehouseListItem, colMap)

		var warehouseIdList = make([]int64, 0)
		err = query.
			Select(wh.Id).
			Where(criterionList...).
			Order(sort).
			Offset(param.PageIndex() * param.PageSize()).
			Limit(param.PageSize()).
			ScanVals(&warehouseIdList)
		if err != nil {
			err = fmt.Errorf("获取仓库Id列表发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		if len(warehouseIdList) == 0 {
			warehouseIdList = append(warehouseIdList, 0)
		}

		var warehouseList = make([]WarehouseListItem, 0)
		err = query.
			Select(colAliasList...).
			Where(wh.Id.In(warehouseIdList)).
			Order(sort).
			ScanStructs(&warehouseList)
		if err != nil {
			err = fmt.Errorf("获取仓库列表发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		var ws = domainStorage.WarehouseStatus{}
		for index := range warehouseList {
			var warehouse = &warehouseList[index]
			var status = ws.GetById(warehouse.Status)

			warehouse.StatusName = status.Name
			warehouse.StatusTag = status.Tag
		}

		c.JSON(http.StatusOK, ActionResult{
			Success:        true,
			Message:        "success",
			WarehouseCount: warehouseCount,
			WarehouseList:  warehouseList,
		})

		return nil
	}))
}
