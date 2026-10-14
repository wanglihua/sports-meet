package gen

import (
	"embed"

	"github.com/flosch/pongo2/v7"
)

//go:embed templates
var templatesFs embed.FS

func GetTemplate(template string) *pongo2.Template {
	templateContent, err := templatesFs.ReadFile(template)
	if err != nil {
		panic(err)
	}

	return pongo2.Must(pongo2.FromBytes(templateContent))
}

func GetEntityTemplate() *pongo2.Template {
	return GetTemplate("templates/entity.tpl")
}

func GetServiceTemplate() *pongo2.Template {
	return GetTemplate("templates/service.tpl")
}

func GetRouteTemplate() *pongo2.Template {
	return GetTemplate("templates/route.tpl")
}

func GetRouteDeleteTemplate() *pongo2.Template {
	return GetTemplate("templates/route_delete.tpl")
}

func GetRouteDetailTemplate() *pongo2.Template {
	return GetTemplate("templates/route_detail.tpl")
}

func GetRouteDetailModelTemplate() *pongo2.Template {
	return GetTemplate("templates/route_detail_model.tpl")
}

func GetRouteListTemplate() *pongo2.Template {
	return GetTemplate("templates/route_list.tpl")
}

func GetRouteSaveTemplate() *pongo2.Template {
	return GetTemplate("templates/route_save.tpl")
}

func GetRouteTestTemplate() *pongo2.Template {
	return GetTemplate("templates/route_test.tpl")
}

func GetVueDetailTemplate() *pongo2.Template {
	return GetTemplate("templates/vue_detail.tpl")
}

func GetVueListTemplate() *pongo2.Template {
	return GetTemplate("templates/vue_list.tpl")
}

func GetTableCommentTemplate() *pongo2.Template {
	return GetTemplate("templates/table_comment.tpl")
}
