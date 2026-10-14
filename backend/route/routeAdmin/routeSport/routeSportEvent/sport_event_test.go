package routeSportEvent

import (
	"testing"

	"sport/core"
	"sport/route/action"
	"sport/server"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestSportEventRoute(t *testing.T) {
	// data prepare
	var db = core.GetDb()
	var _, err = db.Exec(`
TRUNCATE TABLE tbl_sport_event CASCADE;
`)
	if err != nil {
		t.Fatal(err)
	}

	// save
	var saveParam = SportEventSaveActionParam{
		SportMeetId: 0,
		Name:        "",
		Grade:       0,
		Gender:      0,
		Type:        0,
		OrderNum:    0,
	}

	var saveResult SportEventSaveActionResult

	err = action.Test(
		func(engine *gin.Engine) error {
			Route(server.CreateGinAdminGroup(engine))
			return nil
		},
		"/api/admin/sport_event_save",
		action.TestOption{},
		saveParam,
		&saveResult,
	)

	if err != nil {
		t.Fatal(err)
	}

	// update
	var updateParam = SportEventSaveActionParam{
		Id:          saveResult.Id,
		SportMeetId: 0,
		Name:        "",
		Grade:       0,
		Gender:      0,
		Type:        0,
		OrderNum:    0,
	}

	var updateResult SportEventSaveActionResult

	err = action.Test(
		func(engine *gin.Engine) error {
			Route(server.CreateGinAdminGroup(engine))
			return nil
		},
		"/api/admin/sport_event_save",
		action.TestOption{},
		updateParam,
		&updateResult,
	)

	if err != nil {
		t.Fatal(err)
	}

	// detail
	var detailParam = SportEventDetailActionParam{
		Id: saveResult.Id,
	}

	var detailResult SportEventDetailActionResult

	err = action.Test(
		func(engine *gin.Engine) error {
			Route(server.CreateGinAdminGroup(engine))
			return nil
		},
		"/api/admin/sport_event_detail",
		action.TestOption{},
		detailParam,
		&detailResult,
	)

	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, "", detailResult.SportEvent.Name)

	// list
	var listParam = SportEventListActionParam{
		Name: "",
	}

	var listResult SportEventListActionResult

	err = action.Test(
		func(engine *gin.Engine) error {
			Route(server.CreateGinAdminGroup(engine))
			return nil
		},
		"/api/admin/sport_event_list",
		action.TestOption{},
		listParam,
		&listResult,
	)

	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, 1, listResult.SportEventCount)
	assert.Equal(t, saveResult.Id, listResult.SportEventList[0].Id)

	// delete
	var deleteParam = SportEventDeleteActionParam{
		IdList: []int64{saveResult.Id},
	}

	var deleteResult SportEventDeleteActionResult

	err = action.Test(
		func(engine *gin.Engine) error {
			Route(server.CreateGinAdminGroup(engine))
			return nil
		},
		"/api/admin/sport_event_delete",
		action.TestOption{},
		deleteParam,
		&deleteResult,
	)

	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, true, deleteResult.Success)

	// list
	listParam = SportEventListActionParam{}

	err = action.Test(
		func(engine *gin.Engine) error {
			Route(server.CreateGinAdminGroup(engine))
			return nil
		},
		"/api/admin/sport_event_list",
		action.TestOption{},
		listParam,
		&listResult,
	)

	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, 0, listResult.SportEventCount)
}
