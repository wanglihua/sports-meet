package sport_event_score_route

import "github.com/gin-gonic/gin"

func Route(router *gin.RouterGroup) {
	sportEventScoreDeleteRoute(router)
	sportEventScoreDetailRoute(router)
	sportEventScoreExportRoute(router)
	sportEventScoreImportRoute(router)
	sportEventScoreImportTemplateRoute(router)
	sportEventScoreListRoute(router)
	sportEventScoreRankRoute(router)
	sportEventScoreSaveRoute(router)
}
