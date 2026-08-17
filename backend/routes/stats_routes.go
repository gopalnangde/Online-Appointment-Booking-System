package routes

import (
	"backend/controllers"

	"github.com/gin-gonic/gin"
)

// SetupStatsRoutes registers the public stats route.
func SetupStatsRoutes(router *gin.Engine, statsController *controllers.StatsController) {
	router.GET("/api/stats", statsController.GetPublicStats)
}
