package admin_user_route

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

func TestAdminUserRoute(t *testing.T) {
	// data prepare
	var db = core.GetDb()
	var _, err = db.Exec(`
TRUNCATE TABLE tbl_user CASCADE;
TRUNCATE TABLE tbl_admin_user CASCADE;
`)
	if err != nil {
		t.Fatal(err)
	}

	var passwordService = password_service.GetPasswordService()
	var userService = user_service.GetUserService()

	var u = auth_domain.UserTable()

	// data prepare

	var userIdList = make([]int64, 0)
	var loginNameList = make([]string, 0)

	var us = user_status.UserStatus{}
	for num := 1; num <= 3; num++ {
		var salt = passwordService.GenerateSalt()
		var password = passwordService.Encrypt("111111", salt)
		var loginName = fmt.Sprintf("LoginName%d", num)

		// 通过 core.Db 操作 添加几个测试用户 UserEntity
		userId, err := db.Save(u, core.Record{
			u.LoginName:     loginName,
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
		loginNameList = append(loginNameList, loginName)
	}

	// 调用 adminUserAddRoute 添加管理员
	adminUserAdd(t, loginNameList[0])
	adminUserAdd(t, loginNameList[1])

	// 调用 adminUserListRoute 和 查询条件 检查管理员数量
	adminUserListCheck(t, []int64{userIdList[0], userIdList[1]}, 2)

	// 调用 adminUserRemoveRoute 移除管理员
	adminUserRemove(t, userIdList[1])

	// 调用 adminUserListRoute 和 查询条件 检查管理员数量
	adminUserListCheck(t, []int64{userIdList[0]}, 1)
}

func adminUserAdd(t *testing.T, loginName string) {
	var addParam = AdminUserAddParam{
		LoginName: loginName,
	}

	var addResult AdminUserAddResult

	err := action.Test(
		func(engine *gin.Engine) error {
			Route(server.CreateGinAdminGroup(engine))
			return nil
		},
		"/api/admin/admin_user_add",
		action.TestOption{},
		addParam,
		&addResult,
	)

	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, true, addResult.Success)
}

func adminUserRemove(t *testing.T, userId int64) {
	var removeParam = AdminUserRemoveParam{
		UserId: userId,
	}

	var removeResult AdminUserRemoveResult

	err := action.Test(
		func(engine *gin.Engine) error {
			Route(server.CreateGinAdminGroup(engine))
			return nil
		},
		"/api/admin/admin_user_remove",
		action.TestOption{},
		removeParam,
		&removeResult,
	)

	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, true, removeResult.Success)
}

func adminUserListCheck(t *testing.T, expectedUserIdList []int64, total int) {
	var listParam = AdminUserListActionParam{
		LoginName: "LoginName",
	}

	var listResult AdminUserListActionResult

	err := action.Test(
		func(engine *gin.Engine) error {
			Route(server.CreateGinAdminGroup(engine))
			return nil
		},
		"/api/admin/admin_user_list",
		action.TestOption{},
		listParam,
		&listResult,
	)

	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, true, listResult.Success)
	assert.Equal(t, total, listResult.AdminUserTotal)

	var userIdListInResult = make([]int64, 0)
	for _, adminUser := range listResult.AdminUserList {
		userIdListInResult = append(userIdListInResult, int64(adminUser.UserId))
	}

	for _, userId := range expectedUserIdList {
		assert.Contains(t, userIdListInResult, userId)
	}
}
