package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/repository"
)

type CostHandler struct {
	repo repository.CostEventRepo
}

func NewCostHandler(repo repository.CostEventRepo) *CostHandler {
	return &CostHandler{repo: repo}
}

func (h *CostHandler) Summary(c *gin.Context) {
	campaignID := c.Param("campaignId")

	summary, err := h.repo.SumByCampaign(c.Request.Context(), campaignID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	byUseCase, err := h.repo.SumByUseCase(c.Request.Context(), campaignID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"total":     summary,
		"byUseCase": byUseCase,
	})
}

func (h *CostHandler) Events(c *gin.Context) {
	campaignID := c.Param("campaignId")
	limit := 100
	if l := c.Query("limit"); l != "" {
		if n, err := strconv.Atoi(l); err == nil && n > 0 {
			limit = n
		}
	}

	events, err := h.repo.ListByCampaign(c.Request.Context(), campaignID, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, events)
}
