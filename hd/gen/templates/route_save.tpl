package {{ entity.NameSnakeCase }}_route

import (
	"fmt"
	"maps"
	"net/http"
	"strings"
	"unicode/utf8"

	"cube/core"
	"cube/{% if entity.DomainPkg == "" %}domain{% else %}domain/{{ entity.DomainPkg }}{% endif %}"
	"cube/domain/pass_res"
	"cube/route/action"

	"github.com/doug-martin/goqu/v9"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

type {{ entity.NamePascalCase }}SaveActionParam struct {
	{{ entity.NamePascalCase }}DetailModel
}

func (p *{{ entity.NamePascalCase }}SaveActionParam) Validate() error {
{% for field in fieldListWithoutCreateUpdateTime %}{% if field.Type == "string" %}
	// {{ field.NamePascalCase }}
	p.{{ field.NamePascalCase }} = strings.TrimSpace(p.{{ field.NamePascalCase }})
{% if field.Nullable == false %}
	if p.{{ field.NamePascalCase }} == "" {
		return fmt.Errorf("{{ field.Comment }}不能为空")
	}
{% endif %}
	if utf8.RuneCountInString(p.{{ field.NamePascalCase }}) > {{ field.Length }} {
		return fmt.Errorf("{{ field.Comment }}不能超过{{ field.Length }}个字符")
	}
{% endif %}{% endfor %}
	return nil
}

type {{ entity.NamePascalCase }}SaveActionResult struct {
	core.ResultMessage
	Id int64 `json:"id"`
}

func {{ entity.NameCamelCase }}SaveRoute(router *gin.RouterGroup) {
	type ActionParam = {{ entity.NamePascalCase }}SaveActionParam
	type ActionResult = {{ entity.NamePascalCase }}SaveActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:	 pass_res.AdminOnly,
	}

	router.POST("{{ entity.NameSnakeCase }}_save", action.Handle(actionConfig, func(c *gin.Context) error {
		var param = ActionParam{}
		var err = c.ShouldBindWith(&param, binding.JSON)
		if err != nil {
			return core.HandleError(err)
		}

		err = param.Validate()
		if err != nil {
			return core.ValidationError(fmt.Sprint(err))
		}

		var {{ entity.TableAlias }} = {% if entity.DomainPkg == "" %}domain{% else %}{{ entity.DomainPkg }}{% endif %}.{{ entity.NamePascalCase }}Table()

		var paramRecord = core.Record{ {% for field in fieldListWithoutIdCreateUpdateTime %}
			{{ entity.TableAlias }}.{{ field.NamePascalCase }}: param.{{ field.NamePascalCase }},{% endfor %}
		}

		var db = core.GetDb()

		var idSaved = param.Id
		if param.Id <= 0 {
			/*
			var {{ entity.NameCamelCase }}Id int64
			var found, err = db.From({{ entity.TableAlias }}).
				Select({{ entity.TableAlias }}.Id).
				Where({{ entity.TableAlias }}.Name.Eq(param.Name)).
				Limit(1).
				ScanVal(&{{ entity.NameCamelCase }}Id)

			if err != nil {
				return core.HandleError(err)
			}

			if found {
				return core.ValidationError(fmt.Sprintf("指定的{{ entity.Comment }} %s 已经存在", param.Name))
			}
			*/

            var record = {% if entity.DomainPkg == "" %}domain{% else %}{{ entity.DomainPkg }}{% endif %}.{{ entity.NamePascalCase }}Entity{}.GetRecord()
			maps.Copy(record, paramRecord)

			idSaved, err = db.Save({{ entity.TableAlias }}, record)
			if err != nil {
				return core.HandleError(err)
			}
		} else {
			var {{ entity.NameCamelCase }}Id int64

			var found, err = db.From({{ entity.TableAlias }}).
				Select({{ entity.TableAlias }}.Id).
				Where({{ entity.TableAlias }}.Id.Eq(param.Id)).
				Limit(1).
				ScanVal(&{{ entity.NameCamelCase }}Id)

			if err != nil {
				return core.HandleError(err)
			}

			if !found {
				return core.ValidationError(fmt.Sprintf("指定的{{ entity.Comment }} %d 不存在", param.Id))
			}

			/*
			found, err = db.From({{ entity.TableAlias }}).
				Select({{ entity.TableAlias }}.Id).
				Where(goqu.And(
					{{ entity.TableAlias }}.Id.Neq(param.Id),
					{{ entity.TableAlias }}.Name.Eq(param.Name),
				)).
				Limit(1).
				ScanVal(&{{ entity.NameCamelCase }}Id)

			if err != nil {
				return core.HandleError(err)
			}

			if found {
				return core.ValidationError(fmt.Sprintf("指定的{{ entity.Comment }} %s 已经存在", param.Name))
			}
			*/

			var record = core.Record{
				g.Id: param.Id,
			}
			maps.Copy(record, paramRecord)

			_, err = db.Update({{ entity.TableAlias }}, record)
			if err != nil {
				return core.HandleError(err)
			}
		}

		c.JSON(http.StatusOK, ActionResult{
			Success: true,
			Message: "保存成功",
			Id:	     idSaved,
		})

		return nil
	}))
}
