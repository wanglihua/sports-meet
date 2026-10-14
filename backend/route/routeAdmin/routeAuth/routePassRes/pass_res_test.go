package routePassRes

import (
	"testing"

	"sport/core"
	"sport/route/action"
	"sport/server"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestPassResRoute(t *testing.T) {
	// data prepare
	var db = core.GetDb()
	var _, err = db.Exec(`
TRUNCATE TABLE tbl_pass_res CASCADE;
`)
	if err != nil {
		t.Fatal(err)
	}

	// list
	var listParam = PassResListActionParam{
		Name: "",
	}

	var listResult PassResListActionResult

	err = action.Test(
		func(engine *gin.Engine) error {
			Route(server.CreateGinAdminGroup(engine))
			return nil
		},
		"/api/admin/pass_res_list",
		action.TestOption{},
		listParam,
		&listResult,
	)

	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, 0, listResult.PassResCount)
}
