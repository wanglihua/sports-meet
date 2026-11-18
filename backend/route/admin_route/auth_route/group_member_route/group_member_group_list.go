package group_member_route

import (
	"fmt"
	"net/http"
	"strings"

	"cube/core"
	"cube/domain/auth_domain"
	"cube/domain/pass_res"
	"cube/route/action"
	"cube/route/admin_route/auth_route/group_member_route/group_member_list_mode"

	"github.com/doug-martin/goqu/v9"
	"github.com/doug-martin/goqu/v9/exp"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/sirupsen/logrus"
)

type GroupMemberGroupListActionParam struct {
	core.ListParam

	UserId int64 `json:"userId"`

	Name     string `json:"name"`
	ListMode int32  `json:"listMode"`
}

func (p *GroupMemberGroupListActionParam) Validate() error {
	if p.UserId <= 0 {
		return fmt.Errorf("用户Id不能为空")
	}

	return nil
}

type GroupMemberGroupListItem struct {
	Id          int64         `db:"id" json:"id"`
	Name        string        `db:"name" json:"name"`
	Description string        `db:"description" json:"description"`
	CreateTime  core.DateTime `db:"create_time" json:"createTime"`
	UpdateTime  core.DateTime `db:"update_time" json:"updateTime"`
	Member      bool          `db:"-" json:"member"`
}

func (p *GroupMemberGroupListItem) ColMap() map[string]exp.IdentifierExpression {
	var g = auth_domain.GroupTable()
	return map[string]exp.IdentifierExpression{
		"id":          g.Id,
		"name":        g.Name,
		"description": g.Description,
		"create_time": g.CreateTime,
		"update_time": g.UpdateTime,
	}
}

type GroupMemberGroupListActionResult struct {
	core.ResultMessage
	GroupList    []GroupMemberGroupListItem                   `json:"groupList"`
	GroupCount   int                                          `json:"groupCount"`
	ListModeList []group_member_list_mode.GroupMemberListMode `json:"listModeList"`
}

func groupMemberGroupListRoute(routerGroupMember *gin.RouterGroup) {
	type ActionParam = GroupMemberGroupListActionParam
	type ActionResult = GroupMemberGroupListActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     pass_res.AdminOnly,
	}

	routerGroupMember.POST("group_member_group_list", action.Handle(actionConfig, func(c *gin.Context) error {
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

		var userId = param.UserId

		var db = core.GetDb()

		var g = auth_domain.GroupTable()
		var gm = auth_domain.GroupMemberTable()

		var groupListItem = GroupMemberGroupListItem{}

		var colMap = groupListItem.ColMap()
		var colAliasList = core.GetColAliasList(colMap)

		var criterionList = make([]exp.Expression, 0)

		param.Name = strings.TrimSpace(param.Name)
		if param.Name != "" {
			criterionList = append(criterionList, g.Name.Like("%"+param.Name+"%"))
		}

		var query = db.From(g)

		var listMode = group_member_list_mode.GetById(param.ListMode)
		if listMode == group_member_list_mode.Member() {
			query = query.InnerJoin(gm, goqu.On(g.Id.Eq(gm.GroupId))).
				Where(gm.UserId.Eq(userId))
		}

		var groupCount int
		_, err = query.
			Select(goqu.COUNT(exp.Star())).
			Where(criterionList...).
			ScanVal(&groupCount)
		if err != nil {
			logrus.Error(err)
			return err
		}

		var sort = param.GetSort(groupListItem, colMap)

		var groupList = make([]GroupMemberGroupListItem, 0)
		err = query.
			Select(colAliasList...).
			Where(criterionList...).
			Order(sort).
			ScanStructs(&groupList)
		if err != nil {
			err = fmt.Errorf("获取群组列表发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		var groupIdList = make([]int64, 0)
		for _, g := range groupList {
			groupIdList = append(groupIdList, g.Id)
		}

		if len(groupIdList) == 0 {
			groupIdList = append(groupIdList, 0)
		}

		// 只查询成员时，这里其实是多余的，member 肯定是 true
		var groupMemberList = make([]auth_domain.GroupMemberEntity, 0)
		err = db.From(gm).
			Where(goqu.And(
				gm.UserId.Eq(userId),
				gm.GroupId.In(groupIdList),
			)).
			ScanStructs(&groupMemberList)
		if err != nil {
			err = fmt.Errorf("获取群组成员列表发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		var isMember = func(groupId int64) bool {
			for _, m := range groupMemberList {
				if m.GroupId == groupId {
					return true
				}
			}

			return false
		}

		for index := range groupList {
			var group = &groupList[index]

			group.Member = isMember(group.Id)
		}

		c.JSON(http.StatusOK, ActionResult{
			Success:      true,
			Message:      "success",
			GroupCount:   groupCount,
			GroupList:    groupList,
			ListModeList: group_member_list_mode.GetList(),
		})

		return nil
	}))
}
