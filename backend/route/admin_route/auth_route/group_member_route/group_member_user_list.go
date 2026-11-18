package group_member_route

import (
	"fmt"
	"net/http"
	"strings"

	"cube/core"
	"cube/domain/auth_domain"
	"cube/domain/auth_domain/user_status"
	"cube/domain/pass_res"
	"cube/route/action"
	"cube/route/admin_route/auth_route/group_member_route/group_member_list_mode"

	"github.com/doug-martin/goqu/v9"
	"github.com/doug-martin/goqu/v9/exp"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/sirupsen/logrus"
)

type GroupMemberUserListActionParam struct {
	core.ListParam

	GroupId int64 `json:"groupId"`

	LoginName string `json:"loginName"`
	UserName  string `json:"userName"`
	Status    int32  `json:"status"`
	ListMode  int32  `json:"listMode"`
}

func (p *GroupMemberUserListActionParam) Validate() error {
	if p.GroupId <= 0 {
		return fmt.Errorf("群组Id不能为空")
	}

	return nil
}

type GroupMemberUserListItem struct {
	Id         int64         `db:"id" json:"id"`
	LoginName  string        `db:"login_name" json:"loginName"`
	UserName   string        `db:"user_name" json:"userName"`
	Status     int32         `db:"status" json:"status"`
	StatusName string        `db:"-" json:"statusName"`
	StatusTag  string        `db:"-" json:"statusTag"`
	CreateTime core.DateTime `db:"create_time" json:"createTime"`
	UpdateTime core.DateTime `db:"update_time" json:"updateTime"`
	Member     bool          `db:"-" json:"member"`
}

func (p *GroupMemberUserListItem) ColMap() map[string]exp.IdentifierExpression {
	var u = auth_domain.UserTable()
	return map[string]exp.IdentifierExpression{
		"id":          u.Id,
		"login_name":  u.LoginName,
		"user_name":   u.UserName,
		"status":      u.Status,
		"create_time": u.CreateTime,
		"update_time": u.UpdateTime,
	}
}

type GroupMemberUserListActionResult struct {
	core.ResultMessage
	UserList     []GroupMemberUserListItem                    `json:"userList"`
	UserCount    int                                          `json:"userCount"`
	ListModeList []group_member_list_mode.GroupMemberListMode `json:"listModeList"`
}

func groupMemberUserListRoute(routerGroupMember *gin.RouterGroup) {
	type ActionParam = GroupMemberUserListActionParam
	type ActionResult = GroupMemberUserListActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     pass_res.AdminOnly,
	}

	routerGroupMember.POST("group_member_user_list", action.Handle(actionConfig, func(c *gin.Context) error {
		var param ActionParam
		var err = c.ShouldBindWith(&param, binding.JSON)
		if err != nil {
			err = fmt.Errorf("数据绑定错误，%w", err)
			logrus.Error(err)
			return err
		}

		err = param.Validate()
		if err != nil {
			return core.ValidationError(fmt.Sprint(err))
		}

		var groupId = param.GroupId

		var db = core.GetDb()

		var u = auth_domain.UserTable()
		var gm = auth_domain.GroupMemberTable()

		var userListItem = GroupMemberUserListItem{}

		var colMap = userListItem.ColMap()
		var colAliasList = core.GetColAliasList(colMap)

		var criterionList = make([]exp.Expression, 0)

		param.LoginName = strings.TrimSpace(param.LoginName)
		if param.LoginName != "" {
			criterionList = append(criterionList, u.LoginName.Like("%"+param.LoginName+"%"))
		}

		param.UserName = strings.TrimSpace(param.UserName)
		if param.UserName != "" {
			criterionList = append(criterionList, u.UserName.Like("%"+param.UserName+"%"))
		}

		if param.Status != 0 {
			criterionList = append(criterionList, u.Status.Eq(param.Status))
		}

		var query = db.From(u)

		var listMode = group_member_list_mode.GetById(param.ListMode)
		if listMode == group_member_list_mode.Member() {
			query = query.InnerJoin(gm, goqu.On(u.Id.Eq(gm.UserId))).
				Where(gm.GroupId.Eq(groupId))
		}

		var userCount int
		_, err = query.
			Select(goqu.COUNT(exp.Star())).
			Where(criterionList...).
			ScanVal(&userCount)
		if err != nil {
			logrus.Error(err)
			return err
		}

		var sort = param.GetSort(userListItem, colMap)

		var userList = make([]GroupMemberUserListItem, 0)
		err = query.
			Select(colAliasList...).
			Where(criterionList...).
			Order(sort).
			ScanStructs(&userList)
		if err != nil {
			err = fmt.Errorf("获取用户列表发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		var userIdList = make([]int64, 0)
		for _, u := range userList {
			userIdList = append(userIdList, u.Id)
		}

		if len(userIdList) == 0 {
			userIdList = append(userIdList, 0)
		}

		// 只查询成员时，这里其实是多余的，member 肯定是 true
		var groupMemberList = make([]auth_domain.GroupMemberEntity, 0)
		err = db.From(gm).
			Where(goqu.And(
				gm.GroupId.Eq(groupId),
				gm.UserId.In(userIdList),
			)).
			ScanStructs(&groupMemberList)
		if err != nil {
			err = fmt.Errorf("获取群组成员列表发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		var isMember = func(userId int64) bool {
			for _, m := range groupMemberList {
				if m.UserId == userId {
					return true
				}
			}

			return false
		}

		for index := range userList {
			var user = &userList[index]
			var status = user_status.GetById(user.Status)

			user.StatusName = status.Name
			user.StatusTag = status.Tag

			user.Member = isMember(user.Id)
		}

		c.JSON(http.StatusOK, ActionResult{
			Success:      true,
			Message:      "success",
			UserCount:    userCount,
			UserList:     userList,
			ListModeList: group_member_list_mode.GetList(),
		})

		return nil
	}))
}
