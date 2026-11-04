package route{{ entity.NamePascalCase }}

import "github.com/gin-gonic/gin"

func Route(router *gin.RouterGroup) {
	{{ entity.NameCamelCase }}DeleteRoute(router)
	{{ entity.NameCamelCase }}DetailRoute(router)
	{{ entity.NameCamelCase }}ListRoute(router)
	{{ entity.NameCamelCase }}SaveRoute(router)
}
