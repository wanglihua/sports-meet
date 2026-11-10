package gen

import (
	"fmt"
	"os"
	"path"

	"hd/gen/util"

	"github.com/flosch/pongo2/v7"
)

func Gen(justTableComment bool) {
	var err = LoadEnvFile()
	if err != nil {
		panic(err)
	}

	var tableName = GetEnv("TABLE_NAME", "")
	if tableName == "" {
		fmt.Println("未指定数据库表名")
		return
	}

	var tableAlias = GetEnv("TABLE_ALIAS", "")
	if tableAlias == "" {
		fmt.Println("未指定数据库表别名")
		return
	}

	var domainPkg = GetEnv("DOMAIN_PKG", "")

	var entityTpl = GetEntityTemplate()
	var serviceTpl = GetServiceTemplate()
	var routeTpl = GetRouteTemplate()
	var routeDeleteTpl = GetRouteDeleteTemplate()
	var routeDetailTpl = GetRouteDetailTemplate()
	var routeDetailModelTpl = GetRouteDetailModelTemplate()
	var routeListTpl = GetRouteListTemplate()
	var routeSaveTpl = GetRouteSaveTemplate()
	var routeTestTpl = GetRouteTestTemplate()
	var vueDetailTpl = GetVueDetailTemplate()
	var vueListTpl = GetVueListTemplate()
	var tableCommentTpl = GetTableCommentTemplate()

	entity, fieldList := GetEntityFieldsInfo(tableName)
	entity.TableAlias = tableAlias
	entity.DomainPkg = domainPkg

	var fieldListWithoutCreateUpdateTime = make([]FieldInfo, 0)
	var fieldListWithoutIdCreateUpdateTime = make([]FieldInfo, 0)
	for _, field := range fieldList {
		if field.NamePascalCase != "CreateTime" && field.NamePascalCase != "UpdateTime" {
			fieldListWithoutCreateUpdateTime = append(fieldListWithoutCreateUpdateTime, field)

			if field.NamePascalCase != "Id" {
				fieldListWithoutIdCreateUpdateTime = append(fieldListWithoutIdCreateUpdateTime, field)
			}
		}
	}

	prefixLen := len("tbl_")
	var tableNameWithoutPrefix = tableName[prefixLen:]
	// var entityNamePascalCase = util.ToPascalCase(tableNameWithoutPrefix)
	var entityNameSnakeCase = util.ToSnakeCase(tableNameWithoutPrefix)
	var entityNameKebabCase = util.ToKebabCase(tableNameWithoutPrefix)

	var tplContext = pongo2.Context{
		"entity":                             entity,
		"fieldList":                          fieldList,
		"fieldListWithoutCreateUpdateTime":   fieldListWithoutCreateUpdateTime,
		"fieldListWithoutIdCreateUpdateTime": fieldListWithoutIdCreateUpdateTime,
	}

	var outputDir = path.Join(util.GetAppPath(), ".codegen_output")
	err = os.RemoveAll(outputDir)
	if err != nil {
		panic(err)
	}

	err = os.Mkdir(outputDir, 0644)
	if err != nil {
		panic(err)
	}

	var backendOutputDir = path.Join(outputDir, "backend")
	err = os.Mkdir(backendOutputDir, 0644)
	if err != nil {
		panic(err)
	}

	if justTableComment {
		var tableCommentFileName = path.Join(backendOutputDir, tableName+"_comment.sql")

		tableCommentTplOutput, err := tableCommentTpl.Execute(tplContext)
		if err != nil {
			panic(err)
		}

		err = os.WriteFile(tableCommentFileName, []byte(tableCommentTplOutput), 0644)
		if err != nil {
			panic(err)
		}

		fmt.Println("codegen success")

		return
	}

	// domain
	var domainDir = path.Join(backendOutputDir, "domain")
	err = os.Mkdir(domainDir, 0644)
	if err != nil {
		panic(err)
	}

	var entityFileName = path.Join(domainDir, entityNameSnakeCase+"_entity.go")
	if domainPkg != "" {
		var domainPkgDir = path.Join(domainDir, domainPkg)
		err = os.Mkdir(domainPkgDir, 0644)
		if err != nil {
			panic(err)
		}

		entityFileName = path.Join(domainPkgDir, entityNameSnakeCase+"_entity.go")
	}

	entityTplOutput, err := entityTpl.Execute(tplContext)
	if err != nil {
		panic(err)
	}

	err = os.WriteFile(entityFileName, []byte(entityTplOutput), 0644)
	if err != nil {
		panic(err)
	}

	// service
	var serviceDir = path.Join(backendOutputDir, "service")
	err = os.Mkdir(serviceDir, 0644)
	if err != nil {
		panic(err)
	}

	var entityServiceDir = path.Join(serviceDir, fmt.Sprintf("%s_service", entityNameSnakeCase))
	err = os.Mkdir(entityServiceDir, 0644)
	if err != nil {
		panic(err)
	}

	var serviceFileName = path.Join(entityServiceDir, fmt.Sprintf("%s_service.go", entityNameSnakeCase))

	serviceTplOutput, err := serviceTpl.Execute(tplContext)
	if err != nil {
		panic(err)
	}

	err = os.WriteFile(serviceFileName, []byte(serviceTplOutput), 0644)
	if err != nil {
		panic(err)
	}

	// route
	var routeDir = path.Join(backendOutputDir, "route")
	err = os.Mkdir(routeDir, 0644)
	if err != nil {
		panic(err)
	}

	var routeAdminDir = path.Join(routeDir, "admin_route")
	err = os.Mkdir(routeAdminDir, 0644)
	if err != nil {
		panic(err)
	}

	var entityRouteDir = path.Join(routeAdminDir, fmt.Sprintf("%s_route", entityNameSnakeCase))
	err = os.Mkdir(entityRouteDir, 0644)
	if err != nil {
		panic(err)
	}

	var routeFiles = []struct {
		name     string
		template *pongo2.Template
	}{
		{entityNameSnakeCase + ".go", routeTpl},
		{entityNameSnakeCase + "_delete.go", routeDeleteTpl},
		{entityNameSnakeCase + "_detail.go", routeDetailTpl},
		{entityNameSnakeCase + "_detail_model.go", routeDetailModelTpl},
		{entityNameSnakeCase + "_list.go", routeListTpl},
		{entityNameSnakeCase + "_save.go", routeSaveTpl},
		{entityNameSnakeCase + "_test.go", routeTestTpl},
	}

	for _, routeFile := range routeFiles {
		var routeFileName = path.Join(entityRouteDir, routeFile.name)

		routeTplOutput, err := routeFile.template.Execute(tplContext)
		if err != nil {
			panic(err)
		}

		err = os.WriteFile(routeFileName, []byte(routeTplOutput), 0644)
		if err != nil {
			panic(err)
		}
	}

	// frontend
	var frontendOutputDir = path.Join(outputDir, "frontend")
	err = os.Mkdir(frontendOutputDir, 0644)
	if err != nil {
		panic(err)
	}

	var entityFrontendDir = path.Join(frontendOutputDir, entityNameKebabCase)
	err = os.Mkdir(entityFrontendDir, 0644)
	if err != nil {
		panic(err)
	}

	var vueFiles = []struct {
		name     string
		template *pongo2.Template
	}{
		{entityNameKebabCase + "-detail.vue", vueDetailTpl},
		{entityNameKebabCase + "-list.vue", vueListTpl},
	}

	for _, vueFile := range vueFiles {
		var vueFileName = path.Join(entityFrontendDir, vueFile.name)

		routeTplOutput, err := vueFile.template.Execute(tplContext)
		if err != nil {
			panic(err)
		}

		err = os.WriteFile(vueFileName, []byte(routeTplOutput), 0644)
		if err != nil {
			panic(err)
		}
	}

	fmt.Println("codegen success")
}
