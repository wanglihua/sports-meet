package routeSportMeet

import (
	"testing"

	"sport/core"
	"sport/route/action"
	"sport/server"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestSportMeetRoute(t *testing.T) {
	// data prepare
	var db = core.GetDb()
	var _, err = db.Exec(`
TRUNCATE TABLE tbl_sport_meet CASCADE;
`)
	if err != nil {
		t.Fatal(err)
	}

	// save
	var saveParam = SportMeetSaveActionParam{
		Name: "",
	}

	var saveResult SportMeetSaveActionResult

	err = action.Test(
		func(engine *gin.Engine) error {
			Route(server.CreateGinAdminGroup(engine))
			return nil
		},
		"/api/admin/sport_meet_save",
		action.TestOption{},
		saveParam,
		&saveResult,
	)

	if err != nil {
		t.Fatal(err)
	}

	// update
	var updateParam = SportMeetSaveActionParam{
		Id:   saveResult.Id,
		Name: "",
	}

	var updateResult SportMeetSaveActionResult

	err = action.Test(
		func(engine *gin.Engine) error {
			Route(server.CreateGinAdminGroup(engine))
			return nil
		},
		"/api/admin/sport_meet_save",
		action.TestOption{},
		updateParam,
		&updateResult,
	)

	if err != nil {
		t.Fatal(err)
	}

	// detail
	var detailParam = SportMeetDetailActionParam{
		Id: saveResult.Id,
	}

	var detailResult SportMeetDetailActionResult

	err = action.Test(
		func(engine *gin.Engine) error {
			Route(server.CreateGinAdminGroup(engine))
			return nil
		},
		"/api/admin/sport_meet_detail",
		action.TestOption{},
		detailParam,
		&detailResult,
	)

	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, "", detailResult.SportMeet.Name)

	// list
	var listParam = SportMeetListActionParam{
		Name: "",
	}

	var listResult SportMeetListActionResult

	err = action.Test(
		func(engine *gin.Engine) error {
			Route(server.CreateGinAdminGroup(engine))
			return nil
		},
		"/api/admin/sport_meet_list",
		action.TestOption{},
		listParam,
		&listResult,
	)

	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, 1, listResult.SportMeetCount)
	assert.Equal(t, saveResult.Id, listResult.SportMeetList[0].Id)

	// set current
	var setCurrentParam = SportMeetSetCurrentActionParam{
		Id: saveResult.Id,
	}

	var setCurrentResult SportMeetSetCurrentActionResult

	err = action.Test(
		func(engine *gin.Engine) error {
			Route(server.CreateGinAdminGroup(engine))
			return nil
		},
		"/api/admin/sport_meet_set_current",
		action.TestOption{},
		setCurrentParam,
		&setCurrentResult,
	)

	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, true, setCurrentResult.Success)

	// list
	err = action.Test(
		func(engine *gin.Engine) error {
			Route(server.CreateGinAdminGroup(engine))
			return nil
		},
		"/api/admin/sport_meet_list",
		action.TestOption{},
		listParam,
		&listResult,
	)

	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, 1, listResult.SportMeetCount)
	assert.Equal(t, true, listResult.SportMeetList[0].Current)

	// delete
	var deleteParam = SportMeetDeleteActionParam{
		IdList: []int64{saveResult.Id},
	}

	var deleteResult SportMeetDeleteActionResult

	err = action.Test(
		func(engine *gin.Engine) error {
			Route(server.CreateGinAdminGroup(engine))
			return nil
		},
		"/api/admin/sport_meet_delete",
		action.TestOption{},
		deleteParam,
		&deleteResult,
	)

	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, true, deleteResult.Success)

	// list
	listParam = SportMeetListActionParam{}

	err = action.Test(
		func(engine *gin.Engine) error {
			Route(server.CreateGinAdminGroup(engine))
			return nil
		},
		"/api/admin/sport_meet_list",
		action.TestOption{},
		listParam,
		&listResult,
	)

	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, 0, listResult.SportMeetCount)
}
