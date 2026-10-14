package route{{ entity.NamePascalCase }}

import (
	"fmt"
	"net/http"

	"sport/core"
	"sport/{% if entity.DomainPkg == "" %}domain{% else %}domain/{{ entity.DomainPkg }}{% endif %}"
	"sport/domain/passRes"
	"sport/route/action"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/sirupsen/logrus"
)

type {{ entity.NamePascalCase }}DetailActionParam struct {
	Id int64 `json:"id"`
}

type {{ entity.NamePascalCase }}DetailActionResult struct {
	core.ResultMessage
    {{ entity.NamePascalCase }} {{ entity.NamePascalCase }}DetailModel `json:"{{ entity.NameCamelCase }}"`
}

func {{ entity.NameCamelCase }}DetailRoute(routerGroup *gin.RouterGroup) {
	type ActionParam = {{ entity.NamePascalCase }}DetailActionParam
	type ActionResult = {{ entity.NamePascalCase }}DetailActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     passRes.AdminOnly,
	}

	routerGroup.POST("{{ entity.NameSnakeCase }}_detail", action.Handle(actionConfig, func(c *gin.Context) error {
		var param = ActionParam{}
		var err = c.ShouldBindWith(&param, binding.JSON)
		if err != nil {
			err = fmt.Errorf("数据绑定错误，%w", err)
			logrus.Error(err)
			return err
		}

		var db = core.GetDb()

		var {{ entity.TableAlias }} = {% if entity.DomainPkg == "" %}domain{% else %}{{ entity.DomainPkg }}{% endif %}.{{ entity.NamePascalCase }}Table()

		var {{ entity.NameCamelCase }} {% if entity.DomainPkg == "" %}domain{% else %}{{ entity.DomainPkg }}{% endif %}.{{ entity.NamePascalCase }}Entity
		if param.Id <= 0 {
			{{ entity.NameCamelCase }} = {% if entity.DomainPkg == "" %}domain{% else %}{{ entity.DomainPkg }}{% endif %}.{{ entity.NamePascalCase }}Entity{ {% for field in fieldListWithoutCreateUpdateTime %}
                {{ field.NamePascalCase }}: {{ field.DefaultValue|safe }},{% endfor %}
			}
		} else {
			found, err := db.GetById({{ entity.TableAlias }}, param.Id, &{{ entity.NameCamelCase }})

			if err != nil {
				err = fmt.Errorf("按Id获取{{ entity.Comment }}发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			if !found {
				return fmt.Errorf("指定的{{ entity.Comment }} #%d 不存在", param.Id)
			}
		}

		c.JSON(http.StatusOK, ActionResult{
			Success:     true,
			Message:     "success",
			{{ entity.NamePascalCase }}: {{ entity.NamePascalCase }}DetailModel{ {% for field in fieldListWithoutCreateUpdateTime %}
                {{ field.NamePascalCase }}: {{ entity.NameCamelCase }}.{{ field.NamePascalCase }},{% endfor %}
            },
		})

		return nil
	}))
}
