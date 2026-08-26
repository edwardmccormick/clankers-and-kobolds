package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/repository"
)

type ContractHandler struct {
	repo repository.ContractRepo
}

func NewContractHandler(repo repository.ContractRepo) *ContractHandler {
	return &ContractHandler{repo: repo}
}

func (h *ContractHandler) ListActive(c *gin.Context) {
	campaignID := c.Param("campaignId")
	sceneID := c.Query("sceneId")
	if sceneID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "sceneId query parameter is required"})
		return
	}

	contracts, err := h.repo.ListActive(c.Request.Context(), campaignID, sceneID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if contracts == nil {
		contracts = []domain.DMContract{}
	}

	c.JSON(http.StatusOK, contracts)
}
