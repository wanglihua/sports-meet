package routeSportEventScore

import (
	"testing"

	"sport/core"
	"sport/route/action"
	"sport/server"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

func TestSportEventScoreRoute(t *testing.T) {
	// data prepare
	var db = core.GetDb()
	var _, err = db.Exec(`
TRUNCATE TABLE tbl_sport_event_score CASCADE;
`)
	if err != nil {
		t.Fatal(err)
	}

	// save
	var saveParam = SportEventScoreSaveActionParam{
		SportMeetId:  0,
		SportEventId: 0,
		Code:         "",
		Grade:        0,
		ClassNum:     0,
		Gender:       0,
		Name:         "",
		Score:        decimal.NewFromInt(0),
		Rank:         0,
	}

	var saveResult SportEventScoreSaveActionResult

	err = action.Test(
		func(engine *gin.Engine) error {
			Route(server.CreateGinAdminGroup(engine))
			return nil
		},
		"/api/admin/sport_event_score_save",
		action.TestOption{},
		saveParam,
		&saveResult,
	)

	if err != nil {
		t.Fatal(err)
	}

	// update
	var updateParam = SportEventScoreSaveActionParam{
		Id:           saveResult.Id,
		SportMeetId:  0,
		SportEventId: 0,
		Code:         "",
		Grade:        0,
		ClassNum:     0,
		Gender:       0,
		Name:         "",
		Score:        decimal.NewFromInt(0),
		Rank:         0,
	}

	var updateResult SportEventScoreSaveActionResult

	err = action.Test(
		func(engine *gin.Engine) error {
			Route(server.CreateGinAdminGroup(engine))
			return nil
		},
		"/api/admin/sport_event_score_save",
		action.TestOption{},
		updateParam,
		&updateResult,
	)

	if err != nil {
		t.Fatal(err)
	}

	// detail
	var detailParam = SportEventScoreDetailActionParam{
		Id: saveResult.Id,
	}

	var detailResult SportEventScoreDetailActionResult

	err = action.Test(
		func(engine *gin.Engine) error {
			Route(server.CreateGinAdminGroup(engine))
			return nil
		},
		"/api/admin/sport_event_score_detail",
		action.TestOption{},
		detailParam,
		&detailResult,
	)

	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, "", detailResult.SportEventScore.Name)

	// list
	var listParam = SportEventScoreListActionParam{
		Name: "",
	}

	var listResult SportEventScoreListActionResult

	err = action.Test(
		func(engine *gin.Engine) error {
			Route(server.CreateGinAdminGroup(engine))
			return nil
		},
		"/api/admin/sport_event_score_list",
		action.TestOption{},
		listParam,
		&listResult,
	)

	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, 1, listResult.SportEventScoreCount)
	assert.Equal(t, saveResult.Id, listResult.SportEventScoreList[0].Id)

	// delete
	var deleteParam = SportEventScoreDeleteActionParam{
		IdList: []int64{saveResult.Id},
	}

	var deleteResult SportEventScoreDeleteActionResult

	err = action.Test(
		func(engine *gin.Engine) error {
			Route(server.CreateGinAdminGroup(engine))
			return nil
		},
		"/api/admin/sport_event_score_delete",
		action.TestOption{},
		deleteParam,
		&deleteResult,
	)

	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, true, deleteResult.Success)

	// list
	listParam = SportEventScoreListActionParam{}

	err = action.Test(
		func(engine *gin.Engine) error {
			Route(server.CreateGinAdminGroup(engine))
			return nil
		},
		"/api/admin/sport_event_score_list",
		action.TestOption{},
		listParam,
		&listResult,
	)

	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, 0, listResult.SportEventScoreCount)
}
