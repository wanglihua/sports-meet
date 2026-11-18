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

type GroupPassResPassResListActionParam struct {
	core.ListParam

	GroupId int64 `json:"groupId"`

	Name     string `json:"name"`
	CateName string `json:"cateName"`
	ListMode int32  `json:"listMode"`
}

func (p *GroupPassResPassResListActionParam) Validate() error {
	if p.GroupId <= 0 {
		return fmt.Errorf("群组Id不能为空")
	}

	return nil
}

type GroupPassResPassResListItem struct {
	Id          int64         `db:"id" json:"id"`
	CateName    string        `db:"cate_name" json:"cateName"`
	Name        string        `db:"name" json:"name"`
	Description string        `db:"description" json:"description"`
	Ordinal     int64         `db:"ordinal" json:"ordinal"`
	CreateTime  core.DateTime `db:"create_time" json:"createTime"`
	UpdateTime  core.DateTime `db:"update_time" json:"updateTime"`
	Auth        bool          `db:"-" json:"auth"`
}

func (p *GroupPassResPassResListItem) ColMap() map[string]exp.IdentifierExpression {
	var rc = auth_domain.PassResCateTable()
	var pr = auth_domain.PassResTable()
	return map[string]exp.IdentifierExpression{
		"id":          pr.Id,
		"cate_name":   rc.Name,
		"name":        pr.Name,
		"description": pr.Description,
		"ordinal":     pr.Ordinal,
		"create_time": pr.CreateTime,
		"update_time": pr.UpdateTime,
	}
}

type GroupPassResPassResListActionResult struct {
	core.ResultMessage
	PassResList  []GroupPassResPassResListItem                   `json:"passResList"`
	PassResCount int                                             `json:"passResCount"`
	ListModeList []group_pass_res_list_mode.GroupPassResListMode `json:"listModeList"`
}

func groupPassResPassResListRoute(router *gin.RouterGroup) {
	type ActionParam = GroupPassResPassResListActionParam
	type ActionResult = GroupPassResPassResListActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     pass_res.AdminOnly,
	}

	router.POST("group_pass_res_pass_res_list", action.Handle(actionConfig, func(c *gin.Context) error {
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

		var rc = auth_domain.PassResCateTable()
		var pr = auth_domain.PassResTable()
		var gpr = auth_domain.GroupPassResTable()

		var passResListItem = GroupPassResPassResListItem{}

		var colMap = passResListItem.ColMap()
		var colAliasList = core.GetColAliasList(colMap)

		var criterionList = make([]exp.Expression, 0)

		param.Name = strings.TrimSpace(param.Name)
		if param.Name != "" {
			criterionList = append(criterionList, pr.Name.Like("%"+param.Name+"%"))
		}

		param.CateName = strings.TrimSpace(param.CateName)
		if param.CateName != "" {
			criterionList = append(criterionList, rc.Name.Like("%"+param.CateName+"%"))
		}

		var query = db.From(pr).
			InnerJoin(rc, goqu.On(pr.CateId.Eq(rc.Id)))

		var listMode = group_pass_res_list_mode.GetById(param.ListMode)
		if listMode == group_pass_res_list_mode.Auth() {
			query = query.InnerJoin(gpr, goqu.On(pr.Id.Eq(gpr.PassResId))).
				Where(gpr.GroupId.Eq(groupId))
		}

		var passResCount int
		_, err = query.
			Select(goqu.COUNT(exp.Star())).
			Where(criterionList...).
			ScanVal(&passResCount)
		if err != nil {
			logrus.Error(err)
			return err
		}

		var sort = param.GetSort(passResListItem, colMap)

		var passResList = make([]GroupPassResPassResListItem, 0)
		err = query.
			Select(colAliasList...).
			Where(criterionList...).
			Order(sort).
			ScanStructs(&passResList)
		if err != nil {
			err = fmt.Errorf("获取资源列表发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		var passResIdList = make([]int64, 0)
		for _, pr := range passResList {
			passResIdList = append(passResIdList, pr.Id)
		}

		if len(passResIdList) == 0 {
			passResIdList = append(passResIdList, 0)
		}

		// 只查询已授权资源时，这里其实是多余的，auth 肯定是 true
		var groupPassResList = make([]auth_domain.GroupPassResEntity, 0)
		err = db.From(gpr).
			Where(goqu.And(
				gpr.GroupId.Eq(groupId),
				gpr.PassResId.In(passResIdList),
			)).
			ScanStructs(&groupPassResList)
		if err != nil {
			err = fmt.Errorf("获取群组资源授权列表发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		var isAuthorized = func(passResId int64) bool {
			for _, grant := range groupPassResList {
				if grant.PassResId == passResId {
					return true
				}
			}

			return false
		}

		for index := range passResList {
			var r = &passResList[index]
			r.Auth = isAuthorized(r.Id)
		}

		c.JSON(http.StatusOK, ActionResult{
			Success:      true,
			Message:      "success",
			PassResCount: passResCount,
			PassResList:  passResList,
			ListModeList: group_pass_res_list_mode.GetList(),
		})

		return nil
	}))
}
