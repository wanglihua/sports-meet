package group_pass_res_route

import (
	"fmt"
	"net/http"
	"strings"

	"cube/core"
	"cube/domain/auth_domain"
	"cube/domain/pass_res"
	"cube/route/action"
	"cube/route/admin_route/auth_route/group_pass_res_route/group_pass_res_list_mode"

	"github.com/doug-martin/goqu/v9"
	"github.com/doug-martin/goqu/v9/exp"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/sirupsen/logrus"
)

type GroupPassResGroupListActionParam struct {
	core.ListParam

	PassResId int64 `json:"passResId"`

	Name     string `json:"name"`
	ListMode int32  `json:"listMode"`
}

func (p *GroupPassResGroupListActionParam) Validate() error {
	if p.PassResId <= 0 {
		return fmt.Errorf("资源Id不能为空")
	}

	return nil
}

type GroupPassResGroupListItem struct {
	Id          int64         `db:"id" json:"id"`
	Name        string        `db:"name" json:"name"`
	Description string        `db:"description" json:"description"`
	CreateTime  core.DateTime `db:"create_time" json:"createTime"`
	UpdateTime  core.DateTime `db:"update_time" json:"updateTime"`
	Auth        bool          `db:"-" json:"auth"`
}

func (p *GroupPassResGroupListItem) ColMap() map[string]exp.IdentifierExpression {
	var g = auth_domain.GroupTable()
	return map[string]exp.IdentifierExpression{
		"id":          g.Id,
		"name":        g.Name,
		"description": g.Description,
		"create_time": g.CreateTime,
		"update_time": g.UpdateTime,
	}
}

type GroupPassResGroupListActionResult struct {
	core.ResultMessage
	GroupList    []GroupPassResGroupListItem                     `json:"groupList"`
	GroupCount   int                                             `json:"groupCount"`
	ListModeList []group_pass_res_list_mode.GroupPassResListMode `json:"listModeList"`
}

func groupPassResGroupListRoute(router *gin.RouterGroup) {
	type ActionParam = GroupPassResGroupListActionParam
	type ActionResult = GroupPassResGroupListActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     pass_res.AdminOnly,
	}

	router.POST("group_pass_res_group_list", action.Handle(actionConfig, func(c *gin.Context) error {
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

		var passResId = param.PassResId

		var db = core.GetDb()

		var g = auth_domain.GroupTable()
		var gpr = auth_domain.GroupPassResTable()

		var groupListItem = GroupPassResGroupListItem{}

		var colMap = groupListItem.ColMap()
		var colAliasList = core.GetColAliasList(colMap)

		var criterionList = make([]exp.Expression, 0)

		param.Name = strings.TrimSpace(param.Name)
		if param.Name != "" {
			criterionList = append(criterionList, g.Name.Like("%"+param.Name+"%"))
		}

		var query = db.From(g)

		var listMode = group_pass_res_list_mode.GetById(param.ListMode)
		if listMode == group_pass_res_list_mode.Auth() {
			query = query.InnerJoin(gpr, goqu.On(g.Id.Eq(gpr.GroupId))).
				Where(gpr.PassResId.Eq(passResId))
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

		var groupList = make([]GroupPassResGroupListItem, 0)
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

		// 只查询已授权群组时，这里其实是多余的，auth 肯定是 true
		var groupPassResList = make([]auth_domain.GroupPassResEntity, 0)
		err = db.From(gpr).
			Where(goqu.And(
				gpr.PassResId.Eq(passResId),
				gpr.GroupId.In(groupIdList),
			)).
			ScanStructs(&groupPassResList)
		if err != nil {
			err = fmt.Errorf("获取群组资源授权列表发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		var isAuthorized = func(groupId int64) bool {
			for _, grant := range groupPassResList {
				if grant.GroupId == groupId {
					return true
				}
			}

			return false
		}

		for index := range groupList {
			var group = &groupList[index]

			group.Auth = isAuthorized(group.Id)
		}

		c.JSON(http.StatusOK, ActionResult{
			Success:      true,
			Message:      "success",
			GroupCount:   groupCount,
			GroupList:    groupList,
			ListModeList: group_pass_res_list_mode.GetList(),
		})

		return nil
	}))
}
