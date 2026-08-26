package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/repository"
)

type EventHandler struct {
	eventRepo repository.EventRepo
}

func NewEventHandler(eventRepo repository.EventRepo) *EventHandler {
	return &EventHandler{eventRepo: eventRepo}
}

func (h *EventHandler) ListByCampaign(c *gin.Context) {
	campaignID := c.Param("campaignId")
	events, err := h.eventRepo.ListByCampaign(c.Request.Context(), campaignID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if events == nil {
		c.JSON(http.StatusOK, []domain.GameEvent{})
		return
	}
	c.JSON(http.StatusOK, events)
}
