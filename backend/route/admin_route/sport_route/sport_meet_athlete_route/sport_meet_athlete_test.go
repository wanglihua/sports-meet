package sport_meet_athlete_route

import (
	"testing"

	"cube/core"
	"cube/route/action"
	"cube/server"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestSportMeetAthleteRoute(t *testing.T) {
	// data prepare
	var db = core.GetDb()
	var _, err = db.Exec(`
TRUNCATE TABLE tbl_sport_meet_athlete CASCADE;
`)
	if err != nil {
		t.Fatal(err)
	}

	// save
	var saveParam = SportMeetAthleteSaveActionParam{
		SportMeetId: 0,
		Grade:       0,
		ClassNum:    0,
		Gender:      0,
		Code:        "",
		Name:        "",
	}

	var saveResult SportMeetAthleteSaveActionResult

	err = action.Test(
		func(engine *gin.Engine) error {
			Route(server.CreateGinAdminGroup(engine))
			return nil
		},
		"/api/admin/sport_meet_athlete_save",
		action.TestOption{},
		saveParam,
		&saveResult,
	)

	if err != nil {
		t.Fatal(err)
	}

	// update
	var updateParam = SportMeetAthleteSaveActionParam{
		Id:          saveResult.Id,
		SportMeetId: 0,
		Grade:       0,
		ClassNum:    0,
		Gender:      0,
		Code:        "",
		Name:        "",
	}

	var updateResult SportMeetAthleteSaveActionResult

	err = action.Test(
		func(engine *gin.Engine) error {
			Route(server.CreateGinAdminGroup(engine))
			return nil
		},
		"/api/admin/sport_meet_athlete_save",
		action.TestOption{},
		updateParam,
		&updateResult,
	)

	if err != nil {
		t.Fatal(err)
	}

	// detail
	var detailParam = SportMeetAthleteDetailActionParam{
		Id: saveResult.Id,
	}

	var detailResult SportMeetAthleteDetailActionResult

	err = action.Test(
		func(engine *gin.Engine) error {
			Route(server.CreateGinAdminGroup(engine))
			return nil
		},
		"/api/admin/sport_meet_athlete_detail",
		action.TestOption{},
		detailParam,
		&detailResult,
	)

	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, "", detailResult.SportMeetAthlete.Name)

	// list
	var listParam = SportMeetAthleteListActionParam{
		Name: "",
	}

	var listResult SportMeetAthleteListActionResult

	err = action.Test(
		func(engine *gin.Engine) error {
			Route(server.CreateGinAdminGroup(engine))
			return nil
		},
		"/api/admin/sport_meet_athlete_list",
		action.TestOption{},
		listParam,
		&listResult,
	)

	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, 1, listResult.SportMeetAthleteCount)
	assert.Equal(t, saveResult.Id, listResult.SportMeetAthleteList[0].Id)

	// delete
	var deleteParam = SportMeetAthleteDeleteActionParam{
		IdList: []int64{saveResult.Id},
	}

	var deleteResult SportMeetAthleteDeleteActionResult

	err = action.Test(
		func(engine *gin.Engine) error {
			Route(server.CreateGinAdminGroup(engine))
			return nil
		},
		"/api/admin/sport_meet_athlete_delete",
		action.TestOption{},
		deleteParam,
		&deleteResult,
	)

	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, true, deleteResult.Success)

	// list
	listParam = SportMeetAthleteListActionParam{}

	err = action.Test(
		func(engine *gin.Engine) error {
			Route(server.CreateGinAdminGroup(engine))
			return nil
		},
		"/api/admin/sport_meet_athlete_list",
		action.TestOption{},
		listParam,
		&listResult,
	)

	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, 0, listResult.SportMeetAthleteCount)
}
