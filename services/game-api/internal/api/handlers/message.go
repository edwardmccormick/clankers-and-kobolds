package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/repository"
)

type MessageHandler struct {
	repo repository.MessageRepo
}

func NewMessageHandler(repo repository.MessageRepo) *MessageHandler {
	return &MessageHandler{repo: repo}
}

func (h *MessageHandler) ListByCampaign(c *gin.Context) {
	campaignID := c.Param("campaignId")
	msgs, err := h.repo.ListByCampaign(c.Request.Context(), campaignID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if msgs == nil {
		msgs = []domain.GameMessage{}
	}
	c.JSON(http.StatusOK, msgs)
}
