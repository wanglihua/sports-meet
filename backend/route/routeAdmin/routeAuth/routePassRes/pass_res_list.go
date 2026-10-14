package routePassRes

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

type PassResListActionParam struct {
	core.ListParam
	CateName string `form:"cateName"`
	Name     string `json:"name"`
}

type PassResListItem struct {
	Id          int64  `db:"id" json:"id"`
	CateNme     string `db:"cate_name" json:"cateName"`
	Name        string `db:"name" json:"name"`
	Description string `db:"description" json:"description"`
	Ordinal     int64  `db:"ordinal" json:"ordinal"`
}

func (p *PassResListItem) ColMap() map[string]exp.IdentifierExpression {
	var rc = domainAuth.PassResCateTable()
	var pr = domainAuth.PassResTable()
	return map[string]exp.IdentifierExpression{
		"id":          pr.Id,
		"cate_name":   rc.Name,
		"name":        pr.Name,
		"description": pr.Description,
		"ordinal":     pr.Ordinal,
	}
}

type PassResListActionResult struct {
	core.ResultMessage
	PassResList  []PassResListItem `json:"passResList"`
	PassResCount int               `json:"passResCount"`
}

func passResListRoute(routerGroup *gin.RouterGroup) {
	type ActionParam = PassResListActionParam
	type ActionResult = PassResListActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     passRes.AdminOnly,
	}

	routerGroup.POST("pass_res_list", action.Handle(actionConfig, func(c *gin.Context) error {
		var param ActionParam
		var err = c.ShouldBindWith(&param, binding.JSON)
		if err != nil {
			err = fmt.Errorf("数据绑定错误，%w", err)
			logrus.Error(err)
			return err
		}

		var db = core.GetDb()

		var rc = domainAuth.PassResCateTable()
		var pr = domainAuth.PassResTable()

		var passResListItem = PassResListItem{}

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

		var passResCount int
		_, err = query.
			Select(goqu.COUNT(exp.Star())).
			Where(criterionList...).
			ScanVal(&passResCount)
		if err != nil {
			logrus.Error(err)
			return err
		}

		var passResList = make([]PassResListItem, 0)
		err = query.
			Select(colAliasList...).
			Where(criterionList...).
			Order(rc.Ordinal.Asc(), pr.Ordinal.Asc()).
			ScanStructs(&passResList)
		if err != nil {
			err = fmt.Errorf("获取权限资源列表发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		c.JSON(http.StatusOK, ActionResult{
			Success:      true,
			Message:      "success",
			PassResCount: passResCount,
			PassResList:  passResList,
		})

		return nil
	}))
}
