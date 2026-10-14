package routeGroup

import (
	"fmt"
	"net/http"
	"strings"

	"sport/core"
	"sport/domain/domainAuth"
	"sport/domain/passRes"
	"sport/route/action"

	"github.com/doug-martin/goqu/v9"
	"github.com/doug-martin/goqu/v9/exp"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/sirupsen/logrus"
)

type GroupListActionParam struct {
	core.ListParam
	Name string `json:"name"`
}

type GroupListItem struct {
	Id          int64         `db:"id" json:"id"`
	Name        string        `db:"name" json:"name"`
	Description string        `db:"description" json:"description"`
	CreateTime  core.DateTime `db:"create_time" json:"createTime"`
	UpdateTime  core.DateTime `db:"update_time" json:"updateTime"`
}

func (p *GroupListItem) ColMap() map[string]exp.IdentifierExpression {
	var g = domainAuth.GroupTable()
	return map[string]exp.IdentifierExpression{
		"id":          g.Id,
		"name":        g.Name,
		"description": g.Description,
		"create_time": g.CreateTime,
		"update_time": g.UpdateTime,
	}
}

type GroupListActionResult struct {
	core.ResultMessage
	GroupList  []GroupListItem `json:"groupList"`
	GroupCount int             `json:"groupCount"`
}

func groupListRoute(routerGroup *gin.RouterGroup) {
	type ActionParam = GroupListActionParam
	type ActionResult = GroupListActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     passRes.AdminOnly,
	}

	routerGroup.POST("group_list", action.Handle(actionConfig, func(c *gin.Context) error {
		var param ActionParam
		var err = c.ShouldBindWith(&param, binding.JSON)
		if err != nil {
			err = fmt.Errorf("数据绑定错误，%w", err)
			logrus.Error(err)
			return err
		}

		var db = core.GetDb()

		var g = domainAuth.GroupTable()
		var groupListItem = GroupListItem{}

		var colMap = groupListItem.ColMap()
		var colAliasList = core.GetColAliasList(colMap)

		var criterionList = make([]exp.Expression, 0)

		param.Name = strings.TrimSpace(param.Name)
		if param.Name != "" {
			criterionList = append(criterionList, g.Name.Like("%"+param.Name+"%"))
		}

		var query = db.From(g)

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

		var groupList = make([]GroupListItem, 0)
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

		c.JSON(http.StatusOK, ActionResult{
			Success:    true,
			Message:    "success",
			GroupCount: groupCount,
			GroupList:  groupList,
		})

		return nil
	}))
}
