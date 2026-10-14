package route{{ entity.NamePascalCase }}

import (
	"testing"

	"sport/core"
	"sport/route/action"
	"sport/server"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func Test{{ entity.NamePascalCase }}Route(t *testing.T) {
	// data prepare
	var db = core.GetDb()
	var _, err = db.Exec(`
TRUNCATE TABLE {{ entity.TableName }} CASCADE;
`)
	if err != nil {
		t.Fatal(err)
	}

	// save
	var saveParam = {{ entity.NamePascalCase }}SaveActionParam{ {% for field in fieldListWithoutIdCreateUpdateTime %}
        {{ field.NamePascalCase }}: {{ field.DefaultValue|safe }},{% endfor %}
	}

	var saveResult {{ entity.NamePascalCase }}SaveActionResult

	err = action.Test(
		func(engine *gin.Engine) error {
			Route(server.CreateGinAdminGroup(engine))
			return nil
		},
		"/api/admin/{{ entity.NameSnakeCase }}_save",
		action.TestOption{},
		saveParam,
		&saveResult,
	)

	if err != nil {
		t.Fatal(err)
	}

	// update
	var updateParam = {{ entity.NamePascalCase }}SaveActionParam{
		Id:          saveResult.Id,{% for field in fieldListWithoutIdCreateUpdateTime %}
        {{ field.NamePascalCase }}: {{ field.DefaultValue|safe }},{% endfor %}
	}

	var updateResult {{ entity.NamePascalCase }}SaveActionResult

	err = action.Test(
		func(engine *gin.Engine) error {
			Route(server.CreateGinAdminGroup(engine))
			return nil
		},
		"/api/admin/{{ entity.NameSnakeCase }}_save",
		action.TestOption{},
		updateParam,
		&updateResult,
	)

	if err != nil {
		t.Fatal(err)
	}

	// detail
	var detailParam = {{ entity.NamePascalCase }}DetailActionParam{
		Id: saveResult.Id,
	}

	var detailResult {{ entity.NamePascalCase }}DetailActionResult

	err = action.Test(
		func(engine *gin.Engine) error {
			Route(server.CreateGinAdminGroup(engine))
			return nil
		},
		"/api/admin/{{ entity.NameSnakeCase }}_detail",
		action.TestOption{},
		detailParam,
		&detailResult,
	)

	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, "", detailResult.{{ entity.NamePascalCase }}.Name)

	// list
	var listParam = {{ entity.NamePascalCase }}ListActionParam{
		Name: "",
	}

	var listResult {{ entity.NamePascalCase }}ListActionResult

	err = action.Test(
		func(engine *gin.Engine) error {
			Route(server.CreateGinAdminGroup(engine))
			return nil
		},
		"/api/admin/{{ entity.NameSnakeCase }}_list",
		action.TestOption{},
		listParam,
		&listResult,
	)

	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, 1, listResult.{{ entity.NamePascalCase }}Count)
	assert.Equal(t, saveResult.Id, listResult.{{ entity.NamePascalCase }}List[0].Id)

	// delete
	var deleteParam = {{ entity.NamePascalCase }}DeleteActionParam{
		IdList: []int64{saveResult.Id},
	}

	var deleteResult {{ entity.NamePascalCase }}DeleteActionResult

	err = action.Test(
		func(engine *gin.Engine) error {
			Route(server.CreateGinAdminGroup(engine))
			return nil
		},
		"/api/admin/{{ entity.NameSnakeCase }}_delete",
		action.TestOption{},
		deleteParam,
		&deleteResult,
	)

	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, true, deleteResult.Success)

	// list
	listParam = {{ entity.NamePascalCase }}ListActionParam{}

	err = action.Test(
		func(engine *gin.Engine) error {
			Route(server.CreateGinAdminGroup(engine))
			return nil
		},
		"/api/admin/{{ entity.NameSnakeCase }}_list",
		action.TestOption{},
		listParam,
		&listResult,
	)

	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, 0, listResult.{{ entity.NamePascalCase }}Count)
}
