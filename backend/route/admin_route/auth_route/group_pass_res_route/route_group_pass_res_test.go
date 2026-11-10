package group_pass_res_route

import (
	"fmt"
	"testing"

	"cube/core"
	"cube/domain/auth_domain"
	"cube/route/action"
	"cube/server"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestGroupPassResRoute(t *testing.T) {
	// data prepare
	var db = core.GetDb()
	var _, err = db.Exec(`
TRUNCATE TABLE tbl_group CASCADE;
TRUNCATE TABLE tbl_user CASCADE;
TRUNCATE TABLE tbl_pass_res_cate CASCADE;
TRUNCATE TABLE tbl_pass_res CASCADE;
TRUNCATE TABLE tbl_group_pass_res CASCADE;
`)
	if err != nil {
		t.Fatal(err)
	}

	var g = auth_domain.GroupTable()
	var rc = auth_domain.PassResCateTable()
	var pr = auth_domain.PassResTable()

	// data prepare

	var groupIdList = make([]int64, 0)

	for num := 1; num <= 5; num++ {
		groupId, err := db.Save(g, core.Record{
			g.Name:        fmt.Sprintf("group%d", num),
			g.Description: fmt.Sprintf("group%d", num),
		})

		if err != nil {
			t.Fatal(err)
			return
		}

		groupIdList = append(groupIdList, groupId)
	}

	cateId, err := db.Save(rc, core.Record{
		rc.Name:        "cate1",
		rc.Description: "cate1",
		rc.Ordinal:     int64(1),
	})

	if err != nil {
		t.Fatal(err)
		return
	}

	var passResIdList = make([]int64, 0)

	for num := 1; num <= 5; num++ {
		passResId, err := db.Save(pr, core.Record{
			pr.CateId:      cateId,
			pr.Name:        fmt.Sprintf("PassRes%d", num),
			pr.Description: fmt.Sprintf("PassRes%d", num),
			pr.Ordinal:     int64(num),
		})

		if err != nil {
			t.Fatal(err)
			return
		}

		passResIdList = append(passResIdList, passResId)
	}

	// add
	addGroupPassRes(t, groupIdList[0], passResIdList[0])
	addGroupPassRes(t, groupIdList[0], passResIdList[1])
	addGroupPassRes(t, groupIdList[0], passResIdList[2])
	addGroupPassRes(t, groupIdList[0], passResIdList[3])

	// remove
	removeGroupPassRes(t, groupIdList[0], passResIdList[3])

	// list
	groupList1(t, groupIdList, passResIdList)
	groupList2(t, groupIdList, passResIdList)

	passResList1(t, groupIdList, passResIdList)
	passResList2(t, groupIdList, passResIdList)
}

func addGroupPassRes(t *testing.T, groupId int64, passResId int64) {
	var addParam = GroupPassResAddActionParam{
		GroupId:   groupId,
		PassResId: passResId,
	}

	var addResult GroupPassResAddActionResult

	err := action.Test(
		func(engine *gin.Engine) error {
			Route(server.CreateGinAdminGroup(engine))
			return nil
		},
		"/api/admin/group_pass_res_add",
		action.TestOption{},
		addParam,
		&addResult,
	)

	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, true, addResult.Success)
}

func removeGroupPassRes(t *testing.T, groupId int64, passResId int64) {
	var removeParam = GroupPassResRemoveActionParam{
		GroupId:   groupId,
		PassResId: passResId,
	}

	var removeResult GroupPassResRemoveActionResult

	err := action.Test(
		func(engine *gin.Engine) error {
			Route(server.CreateGinAdminGroup(engine))
			return nil
		},
		"/api/admin/group_pass_res_remove",
		action.TestOption{},
		removeParam,
		&removeResult,
	)

	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, true, removeResult.Success)
}

func groupList1(t *testing.T, groupIdList []int64, passResIdList []int64) {
	var lm = GroupPassResListMode{}
	var groupListActionParam = GroupPassResGroupListActionParam{
		PassResId: passResIdList[0],
		ListMode:  lm.Auth().Id,
	}

	var groupListActionResult GroupPassResGroupListActionResult

	err := action.Test(
		func(engine *gin.Engine) error {
			Route(server.CreateGinAdminGroup(engine))
			return nil
		},
		"/api/admin/group_pass_res_group_list",
		action.TestOption{},
		groupListActionParam,
		&groupListActionResult,
	)

	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, true, groupListActionResult.Success)
	assert.Equal(t, groupIdList[0], groupListActionResult.GroupList[0].Id)
}

func groupList2(t *testing.T, groupIdList []int64, passResIdList []int64) {
	var lm = GroupPassResListMode{}
	var groupListActionParam = GroupPassResGroupListActionParam{
		PassResId: passResIdList[4],
		ListMode:  lm.Auth().Id,
	}

	var groupListActionResult GroupPassResGroupListActionResult

	err := action.Test(
		func(engine *gin.Engine) error {
			Route(server.CreateGinAdminGroup(engine))
			return nil
		},
		"/api/admin/group_pass_res_group_list",
		action.TestOption{},
		groupListActionParam,
		&groupListActionResult,
	)

	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, true, groupListActionResult.Success)
	assert.Equal(t, 0, groupListActionResult.GroupCount)
}

func passResList1(t *testing.T, groupIdList []int64, passResIdList []int64) {
	var lm = GroupPassResListMode{}
	var passResListActionParam = GroupPassResPassResListActionParam{
		GroupId:  groupIdList[0],
		ListMode: lm.Auth().Id,
	}

	var passResListActionResult GroupPassResPassResListActionResult

	err := action.Test(
		func(engine *gin.Engine) error {
			Route(server.CreateGinAdminGroup(engine))
			return nil
		},
		"/api/admin/group_pass_res_pass_res_list",
		action.TestOption{},
		passResListActionParam,
		&passResListActionResult,
	)

	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, true, passResListActionResult.Success)
	assert.Equal(t, 3, passResListActionResult.PassResCount)

	var passResIdListInResult = make([]int64, 0)
	for _, passRes := range passResListActionResult.PassResList {
		passResIdListInResult = append(passResIdListInResult, passRes.Id)
	}

	assert.Contains(t, passResIdListInResult, passResIdList[0])
	assert.Contains(t, passResIdListInResult, passResIdList[1])
	assert.Contains(t, passResIdListInResult, passResIdList[2])
}

func passResList2(t *testing.T, groupIdList []int64, passResIdList []int64) {
	var lm = GroupPassResListMode{}
	var passResListActionParam = GroupPassResPassResListActionParam{
		GroupId:  groupIdList[1],
		ListMode: lm.Auth().Id,
	}

	var passResListActionResult GroupPassResPassResListActionResult

	err := action.Test(
		func(engine *gin.Engine) error {
			Route(server.CreateGinAdminGroup(engine))
			return nil
		},
		"/api/admin/group_pass_res_pass_res_list",
		action.TestOption{},
		passResListActionParam,
		&passResListActionResult,
	)

	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, true, passResListActionResult.Success)
	assert.Equal(t, 0, passResListActionResult.PassResCount)
}
