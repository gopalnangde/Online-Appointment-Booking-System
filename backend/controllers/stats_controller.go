package controllers

import (
	"net/http"

	"backend/dto"
	"backend/services"

	"github.com/gin-gonic/gin"
)

// StatsController handles HTTP request for platform analytics.
type StatsController struct {
	statsService services.StatsService
}

// NewStatsController creates a new StatsController instance.
func NewStatsController(statsService services.StatsService) *StatsController {
	return &StatsController{statsService: statsService}
}

// GetPublicStats handles GET /api/stats endpoint (public).
func (ctrl *StatsController) GetPublicStats(c *gin.Context) {
	stats, err := ctrl.statsService.GetPublicStats()
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.APIResponse{
			Success: false,
			Message: "Failed to fetch platform statistics",
		})
		return
	}

	c.JSON(http.StatusOK, dto.APIResponse{
		Success: true,
		Message: "Platform statistics fetched successfully",
		Data:    stats,
	})
}
