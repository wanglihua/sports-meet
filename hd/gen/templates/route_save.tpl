package route{{ entity.NamePascalCase }}

import (
	"fmt"
	"net/http"
	"strings"
	"unicode/utf8"

	"sport/core"
	"sport/{% if entity.DomainPkg == "" %}domain{% else %}domain/{{ entity.DomainPkg }}{% endif %}"
	"sport/domain/passRes"
	"sport/route/action"

	"github.com/doug-martin/goqu/v9"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/sirupsen/logrus"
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

func {{ entity.NameCamelCase }}SaveRoute(routerGroup *gin.RouterGroup) {
	type ActionParam = {{ entity.NamePascalCase }}SaveActionParam
	type ActionResult = {{ entity.NamePascalCase }}SaveActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     passRes.AdminOnly,
	}

	routerGroup.POST("{{ entity.NameSnakeCase }}_save", action.Handle(actionConfig, func(c *gin.Context) error {
		var param = ActionParam{}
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

		var db = core.GetDb()

		var {{ entity.TableAlias }} = {% if entity.DomainPkg == "" %}domain{% else %}{{ entity.DomainPkg }}{% endif %}.{{ entity.NamePascalCase }}Table()

        var idSaved = param.Id
		if param.Id <= 0 {
			var {{ entity.NameCamelCase }}Id int64
			var found, err = db.From({{ entity.TableAlias }}).
				Select({{ entity.TableAlias }}.Id).
				Where({{ entity.TableAlias }}.Name.Eq(param.Name)).
				Limit(1).
				ScanVal(&{{ entity.NameCamelCase }}Id)

			if err != nil {
				err = fmt.Errorf("新增时判断{{ entity.Comment }}名称是否重复发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			if found {
				return fmt.Errorf("指定的{{ entity.Comment }} %s 已经存在", param.Name)
			}

			idSaved, err = db.Save({{ entity.TableAlias }}, core.Record{ {% for field in fieldListWithoutIdCreateUpdateTime %}
                {{ entity.TableAlias }}.{{ field.NamePascalCase }}: param.{{ field.NamePascalCase }},{% endfor %}
			})

			if err != nil {
				err = fmt.Errorf("{{ entity.Comment }}新增保存发生错误，%w", err)
				logrus.Error(err)
				return err
			}
		} else {
			var {{ entity.NameCamelCase }}Id int64

			var found, err = db.From({{ entity.TableAlias }}).
				Select({{ entity.TableAlias }}.Id).
				Where({{ entity.TableAlias }}.Id.Eq(param.Id)).
				Limit(1).
				ScanVal(&{{ entity.NameCamelCase }}Id)

			if err != nil {
				err = fmt.Errorf("按Id判断{{ entity.Comment }}是否存在发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			if !found {
				return fmt.Errorf("指定的{{ entity.Comment }} %d 不存在", param.Id)
			}

			found, err = db.From({{ entity.TableAlias }}).
				Select({{ entity.TableAlias }}.Id).
				Where(goqu.And(
					{{ entity.TableAlias }}.Id.Neq(param.Id),
					{{ entity.TableAlias }}.Name.Eq(param.Name),
				)).
				Limit(1).
				ScanVal(&{{ entity.NameCamelCase }}Id)

			if err != nil {
				err = fmt.Errorf("更新时判断{{ entity.Comment }}名称是否重复发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			if found {
				return fmt.Errorf("指定的{{ entity.Comment }} %s 已经存在", param.Name)
			}

			_, err = db.Update({{ entity.TableAlias }}, core.Record{ {% for field in fieldListWithoutCreateUpdateTime %}
                {{ entity.TableAlias }}.{{ field.NamePascalCase }}: param.{{ field.NamePascalCase }},{% endfor %}
			})

			if err != nil {
				err = fmt.Errorf("{{ entity.Comment }}更新保存发生错误，%w", err)
				logrus.Error(err)
				return err
			}
		}

		c.JSON(http.StatusOK, ActionResult{
			Success: true,
			Message: "保存成功",
			Id:      idSaved,
		})

		return nil
	}))
}
