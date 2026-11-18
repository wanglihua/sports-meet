package group_member_route

import (
	"fmt"
	"testing"

	"cube/core"
	"cube/domain/auth_domain"
	"cube/domain/auth_domain/user_status"
	"cube/route/action"
	"cube/server"
	"cube/service/auth/password_service"
	"cube/service/auth/user_service"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestGroupMemberRoute(t *testing.T) {
	// data prepare
	var db = core.GetDb()
	var _, err = db.Exec(`
TRUNCATE TABLE tbl_group CASCADE;
TRUNCATE TABLE tbl_user CASCADE;
TRUNCATE TABLE tbl_group_member CASCADE;
`)
	if err != nil {
		t.Fatal(err)
	}

	var passwordService = password_service.GetPasswordService()
	var userService = user_service.GetUserService()

	var g = auth_domain.GroupTable()
	var u = auth_domain.UserTable()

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

	var userIdList = make([]int64, 0)

	var us = user_status.UserStatus{}
	for num := 1; num <= 5; num++ {
		var salt = passwordService.GenerateSalt()
		var password = passwordService.Encrypt("111111", salt)

		userId, err := db.Save(u, core.Record{
			u.LoginName:     fmt.Sprintf("LoginName%d", num),
			u.UserName:      fmt.Sprintf("UserName%d", num),
			u.Password:      password,
			u.Salt:          salt,
			u.LastLoginTime: userService.GetDefaultLastLoginTime(),
			u.Status:        us.Enabled().Id,
		})

		if err != nil {
			t.Fatal(err)
			return
		}

		userIdList = append(userIdList, userId)
	}

	// Add
	addMember(t, groupIdList[0], userIdList[0])
	addMember(t, groupIdList[0], userIdList[1])
	addMember(t, groupIdList[0], userIdList[2])
	addMember(t, groupIdList[0], userIdList[3])

	// remove
	removeMember(t, groupIdList[0], userIdList[3])

	// list
	groupList1(t, groupIdList, userIdList)
	groupList2(t, groupIdList, userIdList)

	userList1(t, groupIdList, userIdList)
	userList2(t, groupIdList, userIdList)
}

func addMember(t *testing.T, groupId int64, userId int64) {
	var addParam = GroupMemberAddActionParam{
		GroupId: groupId,
		UserId:  userId,
	}

	var addResult GroupMemberAddActionResult

	err := action.Test(
		func(engine *gin.Engine) error {
			Route(server.CreateGinAdminGroup(engine))
			return nil
		},
		"/api/admin/group_member_add",
		action.TestOption{},
		addParam,
		&addResult,
	)

	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, true, addResult.Success)
}

func removeMember(t *testing.T, groupId int64, userId int64) {
	var removeParam = GroupMemberRemoveActionParam{
		GroupId: groupId,
		UserId:  userId,
	}

	var removeResult GroupMemberRemoveActionResult

	err := action.Test(
		func(engine *gin.Engine) error {
			Route(server.CreateGinAdminGroup(engine))
			return nil
		},
		"/api/admin/group_member_remove",
		action.TestOption{},
		removeParam,
		&removeResult,
	)

	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, true, removeResult.Success)
}

func groupList1(t *testing.T, groupIdList []int64, userIdList []int64) {
	var lm = GroupMemberListMode{}
	var groupListActionParam = GroupMemberGroupListActionParam{
		UserId:   userIdList[0],
		ListMode: lm.Member().Id,
	}

	var groupListActionResult GroupMemberGroupListActionResult

	err := action.Test(
		func(engine *gin.Engine) error {
			Route(server.CreateGinAdminGroup(engine))
			return nil
		},
		"/api/admin/group_member_group_list",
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

func groupList2(t *testing.T, groupIdList []int64, userIdList []int64) {
	var lm = GroupMemberListMode{}
	var groupListActionParam = GroupMemberGroupListActionParam{
		UserId:   userIdList[3],
		ListMode: lm.Member().Id,
	}

	var groupListActionResult GroupMemberGroupListActionResult

	err := action.Test(
		func(engine *gin.Engine) error {
			Route(server.CreateGinAdminGroup(engine))
			return nil
		},
		"/api/admin/group_member_group_list",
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

func userList1(t *testing.T, groupIdList []int64, userIdList []int64) {
	var lm = GroupMemberListMode{}
	var userListActionParam = GroupMemberUserListActionParam{
		GroupId:  groupIdList[0],
		ListMode: lm.Member().Id,
	}

	var userListActionResult GroupMemberUserListActionResult

	err := action.Test(
		func(engine *gin.Engine) error {
			Route(server.CreateGinAdminGroup(engine))
			return nil
		},
		"/api/admin/group_member_user_list",
		action.TestOption{},
		userListActionParam,
		&userListActionResult,
	)

	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, true, userListActionResult.Success)
	assert.Equal(t, 3, userListActionResult.UserCount)

	var userIdListInResult = make([]int64, 0)
	for _, user := range userListActionResult.UserList {
		userIdListInResult = append(userIdListInResult, user.Id)
	}

	assert.Contains(t, userIdListInResult, userIdList[0])
	assert.Contains(t, userIdListInResult, userIdList[1])
	assert.Contains(t, userIdListInResult, userIdList[2])
}

func userList2(t *testing.T, groupIdList []int64, userIdList []int64) {
	var lm = GroupMemberListMode{}
	var userListActionParam = GroupMemberUserListActionParam{
		GroupId:  groupIdList[1],
		ListMode: lm.Member().Id,
	}

	var userListActionResult GroupMemberUserListActionResult

	err := action.Test(
		func(engine *gin.Engine) error {
			Route(server.CreateGinAdminGroup(engine))
			return nil
		},
		"/api/admin/group_member_user_list",
		action.TestOption{},
		userListActionParam,
		&userListActionResult,
	)

	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, true, userListActionResult.Success)
	assert.Equal(t, 0, userListActionResult.UserCount)
}
