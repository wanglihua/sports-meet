package user_route

import (
	"testing"

	"cube/core"
	"cube/domain/auth_domain/user_status"
	"cube/route/action"
	"cube/server"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestUserRoute(t *testing.T) {
	// data prepare
	var db = core.GetDb()
	var _, err = db.Exec(`
TRUNCATE TABLE tbl_user CASCADE;
`)
	if err != nil {
		t.Fatal(err)
	}

	var us = user_status.UserStatus{}

	// save
	var saveParam = UserSaveActionParam{
		LoginName:     "test",
		UserName:      "test",
		Password:      "test_test",
		PasswordAgain: "test_test",
		Status:        us.Enabled().Id,
	}

	var saveResult UserSaveActionResult

	err = action.Test(
		func(engine *gin.Engine) error {
			Route(server.CreateGinAdminGroup(engine))
			return nil
		},
		"/api/admin/user_save",
		action.TestOption{},
		saveParam,
		&saveResult,
	)

	if err != nil {
		t.Fatal(err)
	}

	// update
	var updateParam = UserSaveActionParam{
		Id:        saveResult.Id,
		LoginName: "test update",
		UserName:  "test update",
		Password:  "",
		Status:    us.Enabled().Id,
	}

	var updateResult UserSaveActionResult

	err = action.Test(
		func(engine *gin.Engine) error {
			Route(server.CreateGinAdminGroup(engine))
			return nil
		},
		"/api/admin/user_save",
		action.TestOption{},
		updateParam,
		&updateResult,
	)

	if err != nil {
		t.Fatal(err)
	}

	// detail
	var detailParam = UserDetailActionParam{
		Id: saveResult.Id,
	}

	var detailResult UserDetailActionResult

	err = action.Test(
		func(engine *gin.Engine) error {
			Route(server.CreateGinAdminGroup(engine))
			return nil
		},
		"/api/admin/user_detail",
		action.TestOption{},
		detailParam,
		&detailResult,
	)

	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, "test update", detailResult.User.LoginName)

	// list
	var listParam = UserListActionParam{
		LoginName: "test",
	}

	var listResult UserListActionResult

	err = action.Test(
		func(engine *gin.Engine) error {
			Route(server.CreateGinAdminGroup(engine))
			return nil
		},
		"/api/admin/user_list",
		action.TestOption{},
		listParam,
		&listResult,
	)

	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, 1, listResult.UserCount)
	assert.Equal(t, saveResult.Id, listResult.UserList[0].Id)
	assert.Equal(t, us.Enabled().Id, listResult.UserList[0].Status)
	assert.Equal(t, us.Enabled().Name, listResult.UserList[0].StatusName)

	// delete
	var deleteParam = UserDeleteActionParam{
		IdList: []int64{saveResult.Id},
	}

	var deleteResult UserDeleteActionResult

	err = action.Test(
		func(engine *gin.Engine) error {
			Route(server.CreateGinAdminGroup(engine))
			return nil
		},
		"/api/admin/user_delete",
		action.TestOption{},
		deleteParam,
		&deleteResult,
	)

	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, true, deleteResult.Success)

	// list
	listParam = UserListActionParam{
		LoginName: "test",
	}

	err = action.Test(
		func(engine *gin.Engine) error {
			Route(server.CreateGinAdminGroup(engine))
			return nil
		},
		"/api/admin/user_list",
		action.TestOption{},
		listParam,
		&listResult,
	)

	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, 0, listResult.UserCount)
}
