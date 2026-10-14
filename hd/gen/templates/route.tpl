package route{{ entity.NamePascalCase }}

import "github.com/gin-gonic/gin"

func Route(routerGroup *gin.RouterGroup) {
	{{ entity.NameCamelCase }}DeleteRoute(routerGroup)
	{{ entity.NameCamelCase }}DetailRoute(routerGroup)
	{{ entity.NameCamelCase }}ListRoute(routerGroup)
	{{ entity.NameCamelCase }}SaveRoute(routerGroup)
}
