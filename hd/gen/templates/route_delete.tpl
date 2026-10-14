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

type {{ entity.NamePascalCase }}DeleteActionParam struct {
	IdList []int64 `json:"idList"`
}

func (p *{{ entity.NamePascalCase }}DeleteActionParam) Validate() error {
	if len(p.IdList) == 0 {
		return fmt.Errorf("请选择要删除的{{ entity.Comment }}")
	}
	return nil
}

type {{ entity.NamePascalCase }}DeleteActionResult struct {
	core.ResultMessage
}

func {{ entity.NameCamelCase }}DeleteRoute(routerGroup *gin.RouterGroup) {
	type ActionParam = {{ entity.NamePascalCase }}DeleteActionParam
	type ActionResult = {{ entity.NamePascalCase }}DeleteActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     passRes.AdminOnly,
	}

	routerGroup.POST("{{ entity.NameSnakeCase }}_delete", action.Handle(actionConfig, func(c *gin.Context) error {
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

		err = db.BatchDelete({{ entity.TableAlias }}, {{ entity.TableAlias }}.Id.In(param.IdList))
		if err != nil {
			err = fmt.Errorf("批量删除{{ entity.Comment }}发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		c.JSON(http.StatusOK, ActionResult{
			Success: true,
			Message: "删除成功",
		})

		return nil
	}))
}
