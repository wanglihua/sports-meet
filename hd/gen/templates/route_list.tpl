package route{{ entity.NamePascalCase }}

import (
	"fmt"
	"net/http"
	"strings"

	"sport/core"
	"sport/{% if entity.DomainPkg == "" %}domain{% else %}domain/{{ entity.DomainPkg }}{% endif %}"
	"sport/domain/passRes"
	"sport/route/action"

	"github.com/doug-martin/goqu/v9"
	"github.com/doug-martin/goqu/v9/exp"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/sirupsen/logrus"
)

type {{ entity.NamePascalCase }}ListActionParam struct {
	core.ListParam
	Name string `json:"name"`
}

type {{ entity.NamePascalCase }}ListItem struct { {% for field in fieldList %}
    {{ field.NamePascalCase }} {{ field.Type }} `db:"{{ field.NameSnakeCase }}" json:"{{ field.NameCamelCase }}"`{% endfor %}
}

func (p *{{ entity.NamePascalCase }}ListItem) ColMap() map[string]exp.IdentifierExpression {
	var {{ entity.TableAlias }} = {% if entity.DomainPkg == "" %}domain{% else %}{{ entity.DomainPkg }}{% endif %}.{{ entity.NamePascalCase }}Table()
	return map[string]exp.IdentifierExpression{ {% for field in fieldList %}
        "{{ field.NameSnakeCase }}": {{ entity.TableAlias }}.{{ field.NamePascalCase }},{% endfor %}
	}
}

type {{ entity.NamePascalCase }}ListActionResult struct {
	core.ResultMessage
	{{ entity.NamePascalCase }}List  []{{ entity.NamePascalCase }}ListItem `json:"{{ entity.NameCamelCase }}List"`
	{{ entity.NamePascalCase }}Count int             `json:"{{ entity.NameCamelCase }}Count"`
}

func {{ entity.NameCamelCase }}ListRoute(routerGroup *gin.RouterGroup) {
	type ActionParam = {{ entity.NamePascalCase }}ListActionParam
	type ActionResult = {{ entity.NamePascalCase }}ListActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     passRes.AdminOnly,
	}

	routerGroup.POST("{{ entity.NameSnakeCase }}_list", action.Handle(actionConfig, func(c *gin.Context) error {
		var param ActionParam
		var err = c.ShouldBindWith(&param, binding.JSON)
		if err != nil {
			err = fmt.Errorf("数据绑定错误，%w", err)
			logrus.Error(err)
			return err
		}

		var db = core.GetDb()

		var {{ entity.TableAlias }} = {% if entity.DomainPkg == "" %}domain{% else %}{{ entity.DomainPkg }}{% endif %}.{{ entity.NamePascalCase }}Table()

		var {{ entity.NameCamelCase }}ListItem = {{ entity.NamePascalCase }}ListItem{}

		var colMap = {{ entity.NameCamelCase }}ListItem.ColMap()
		var colAliasList = core.GetColAliasList(colMap)

		var criterionList = make([]exp.Expression, 0)

		param.Name = strings.TrimSpace(param.Name)
		if param.Name != "" {
			criterionList = append(criterionList, {{ entity.TableAlias }}.Name.Like("%"+param.Name+"%"))
		}

		var query = db.From({{ entity.TableAlias }})

		var {{ entity.NameCamelCase }}Count int
		_, err = query.
			Select(goqu.COUNT(exp.Star())).
			Where(criterionList...).
			ScanVal(&{{ entity.NameCamelCase }}Count)
		if err != nil {
			logrus.Error(err)
			return err
		}

		var sort = param.GetSort({{ entity.NameCamelCase }}ListItem, colMap)

		var {{ entity.NameCamelCase }}IdList = make([]int64, 0)
		err = query.
			Select({{ entity.TableAlias }}.Id).
			Where(criterionList...).
			Order(sort).
			Offset(param.PageIndex()*param.PageSize()).
			Limit(param.PageSize()).
			ScanVals(&{{ entity.NameCamelCase }}IdList)
		if err != nil {
			err = fmt.Errorf("获取{{ entity.Comment }}Id列表发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		if len({{ entity.NameCamelCase }}IdList) == 0 {
			{{ entity.NameCamelCase }}IdList = append({{ entity.NameCamelCase }}IdList, 0)
		}

		var {{ entity.NameCamelCase }}List = make([]{{ entity.NamePascalCase }}ListItem, 0)
		err = query.
			Select(colAliasList...).
			Where({{ entity.TableAlias }}.Id.In({{ entity.NameCamelCase }}IdList)).
			Order(sort).
			ScanStructs(&{{ entity.NameCamelCase }}List)
		if err != nil {
			err = fmt.Errorf("获取{{ entity.Comment }}列表发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		c.JSON(http.StatusOK, ActionResult{
			Success:    true,
			Message:    "success",
			{{ entity.NamePascalCase }}Count: {{ entity.NameCamelCase }}Count,
			{{ entity.NamePascalCase }}List:  {{ entity.NameCamelCase }}List,
		})

		return nil
	}))
}
