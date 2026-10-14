package routeWarehouse

import (
	"testing"

	"sport/core"
	"sport/route/action"
	"sport/server"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestWarehouseRoute(t *testing.T) {
	// data prepare
	var db = core.GetDb()
	var _, err = db.Exec(`
TRUNCATE TABLE tbl_warehouse CASCADE;
`)
	if err != nil {
		t.Fatal(err)
	}

	// save
	var saveParam = WarehouseSaveActionParam{
		Code:        "test1",
		Name:        "test1",
		Description: "test1",
		Status:      0,
	}

	var saveResult WarehouseSaveActionResult

	err = action.Test(
		func(engine *gin.Engine) error {
			Route(server.CreateGinAdminGroup(engine))
			return nil
		},
		"/api/admin/warehouse_save",
		action.TestOption{},
		saveParam,
		&saveResult,
	)

	if err != nil {
		t.Fatal(err)
	}

	// update
	var updateParam = WarehouseSaveActionParam{
		Id:          saveResult.Id,
		Code:        "test2",
		Name:        "test2",
		Description: "test2",
		Status:      0,
	}

	var updateResult WarehouseSaveActionResult

	err = action.Test(
		func(engine *gin.Engine) error {
			Route(server.CreateGinAdminGroup(engine))
			return nil
		},
		"/api/admin/warehouse_save",
		action.TestOption{},
		updateParam,
		&updateResult,
	)

	if err != nil {
		t.Fatal(err)
	}

	// detail
	var detailParam = WarehouseDetailActionParam{
		Id: saveResult.Id,
	}

	var detailResult WarehouseDetailActionResult

	err = action.Test(
		func(engine *gin.Engine) error {
			Route(server.CreateGinAdminGroup(engine))
			return nil
		},
		"/api/admin/warehouse_detail",
		action.TestOption{},
		detailParam,
		&detailResult,
	)

	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, "test2", detailResult.Warehouse.Name)

	// list
	var listParam = WarehouseListActionParam{
		Name: "test",
	}

	var listResult WarehouseListActionResult

	err = action.Test(
		func(engine *gin.Engine) error {
			Route(server.CreateGinAdminGroup(engine))
			return nil
		},
		"/api/admin/warehouse_list",
		action.TestOption{},
		listParam,
		&listResult,
	)

	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, 1, listResult.WarehouseCount)
	assert.Equal(t, saveResult.Id, listResult.WarehouseList[0].Id)

	// delete
	var deleteParam = WarehouseDeleteActionParam{
		IdList: []int64{saveResult.Id},
	}

	var deleteResult WarehouseDeleteActionResult

	err = action.Test(
		func(engine *gin.Engine) error {
			Route(server.CreateGinAdminGroup(engine))
			return nil
		},
		"/api/admin/warehouse_delete",
		action.TestOption{},
		deleteParam,
		&deleteResult,
	)

	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, true, deleteResult.Success)

	// list
	listParam = WarehouseListActionParam{}

	err = action.Test(
		func(engine *gin.Engine) error {
			Route(server.CreateGinAdminGroup(engine))
			return nil
		},
		"/api/admin/warehouse_list",
		action.TestOption{},
		listParam,
		&listResult,
	)

	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, 0, listResult.WarehouseCount)
}
