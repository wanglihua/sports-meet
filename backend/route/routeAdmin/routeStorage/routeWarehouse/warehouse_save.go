package routeWarehouse

import (
	"fmt"
	"net/http"
	"strings"
	"unicode/utf8"

	"sport/core"
	"sport/domain/domainStorage"
	"sport/domain/passRes"
	"sport/route/action"

	"github.com/doug-martin/goqu/v9"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/sirupsen/logrus"
)

type WarehouseSaveActionParam struct {
	WarehouseDetailModel
}

func (p *WarehouseSaveActionParam) Validate() error {
	// Code
	p.Code = strings.TrimSpace(p.Code)

	if p.Code == "" {
		return fmt.Errorf("编码不能为空")
	}

	if utf8.RuneCountInString(p.Code) > 20 {
		return fmt.Errorf("编码不能超过20个字符")
	}

	// Name
	p.Name = strings.TrimSpace(p.Name)

	if p.Name == "" {
		return fmt.Errorf("名称不能为空")
	}

	if utf8.RuneCountInString(p.Name) > 200 {
		return fmt.Errorf("仓库名称不能超过200个字符")
	}

	// Description
	p.Description = strings.TrimSpace(p.Description)

	if p.Description == "" {
		return fmt.Errorf("描述不能为空")
	}

	if utf8.RuneCountInString(p.Description) > 300 {
		return fmt.Errorf("仓库名称不能超过300个字符")
	}

	// Status
	var ws = domainStorage.WarehouseStatus{}
	var status = ws.GetById(p.Status)
	if status.Id == ws.None().Id {
		return fmt.Errorf("状态不能为空")
	}

	return nil
}

type WarehouseSaveActionResult struct {
	core.ResultMessage
	Id int64 `json:"id"`
}

func warehouseSaveRoute(routerGroup *gin.RouterGroup) {
	type ActionParam = WarehouseSaveActionParam
	type ActionResult = WarehouseSaveActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     passRes.Warehouse,
	}

	routerGroup.POST("warehouse_save", action.Handle(actionConfig, func(c *gin.Context) error {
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

		var idSaved = param.Id
		if param.Id <= 0 {
			var warehouseId int64

			var found, err = db.From(wh).
				Select(wh.Id).
				Where(wh.Code.Eq(param.Code)).
				Limit(1).
				ScanVal(&warehouseId)

			if err != nil {
				err = fmt.Errorf("新增时判断仓库编码是否重复发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			if found {
				return fmt.Errorf("指定的仓库编码 %s 已经存在", param.Code)
			}

			found, err = db.From(wh).
				Select(wh.Id).
				Where(wh.Name.Eq(param.Name)).
				Limit(1).
				ScanVal(&warehouseId)

			if err != nil {
				err = fmt.Errorf("新增时判断仓库名称是否重复发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			if found {
				return fmt.Errorf("指定的仓库 %s 已经存在", param.Name)
			}

			idSaved, err = db.Save(wh, core.Record{
				wh.Code:        param.Code,
				wh.Name:        param.Name,
				wh.Description: param.Description,
				wh.Status:      param.Status,
			})

			if err != nil {
				err = fmt.Errorf("仓库新增保存发生错误，%w", err)
				logrus.Error(err)
				return err
			}
		} else {
			var warehouseId int64

			var found, err = db.From(wh).
				Select(wh.Id).
				Where(wh.Id.Eq(param.Id)).
				Limit(1).
				ScanVal(&warehouseId)

			if err != nil {
				err = fmt.Errorf("按Id判断仓库是否存在发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			if !found {
				return fmt.Errorf("指定的仓库 %d 不存在", param.Id)
			}

			found, err = db.From(wh).
				Select(wh.Id).
				Where(goqu.And(
					wh.Id.Neq(param.Id),
					wh.Code.Eq(param.Code),
				)).
				Limit(1).
				ScanVal(&warehouseId)

			if err != nil {
				err = fmt.Errorf("更新时判断仓库编码是否重复发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			if found {
				return fmt.Errorf("指定的仓库编码 %s 已经存在", param.Code)
			}

			found, err = db.From(wh).
				Select(wh.Id).
				Where(goqu.And(
					wh.Id.Neq(param.Id),
					wh.Name.Eq(param.Name),
				)).
				Limit(1).
				ScanVal(&warehouseId)

			if err != nil {
				err = fmt.Errorf("更新时判断仓库名称是否重复发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			if found {
				return fmt.Errorf("指定的仓库 %s 已经存在", param.Name)
			}

			_, err = db.Update(wh, core.Record{
				wh.Id:          param.Id,
				wh.Code:        param.Code,
				wh.Name:        param.Name,
				wh.Description: param.Description,
				wh.Status:      param.Status,
			})

			if err != nil {
				err = fmt.Errorf("仓库更新保存发生错误，%w", err)
				logrus.Error(err)
				return err
			}
		}

		c.JSON(http.StatusOK, ActionResult{
			Success: true,
			Message: "保存成功",
			Id:      idSaved,
		})

		return nil
	}))
}
