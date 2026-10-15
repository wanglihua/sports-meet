package routeSportEventScore

import "github.com/gin-gonic/gin"

func Route(routerGroup *gin.RouterGroup) {
	sportEventScoreDeleteRoute(routerGroup)
	sportEventScoreDetailRoute(routerGroup)
	sportEventScoreExportRoute(routerGroup)
	sportEventScoreImportRoute(routerGroup)
	sportEventScoreImportTemplateRoute(routerGroup)
	sportEventScoreListRoute(routerGroup)
	sportEventScoreRankRoute(routerGroup)
	sportEventScoreSaveRoute(routerGroup)
}
