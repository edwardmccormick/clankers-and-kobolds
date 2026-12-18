package handlers

import (
	"context"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/api/middleware"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
	turnservice "github.com/tedmccormick/referee-loop/services/game-api/internal/services/turn"
)

type TurnHandler struct {
	orchestrator *turnservice.Orchestrator
}

func NewTurnHandler(orchestrator *turnservice.Orchestrator) *TurnHandler {
	return &TurnHandler{orchestrator: orchestrator}
}

func (h *TurnHandler) Submit(c *gin.Context) {
	var req domain.SubmitTurnRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.Say == "" && req.Do == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "at least one of 'say' or 'do' is required"})
		return
	}
	ctx := c.Request.Context()
	if user := middleware.GetUser(c); user != nil {
		ctx = context.WithValue(ctx, turnservice.UserIDKey, user.ID)
	}
	if middleware.IsNearLimit(c) {
		ctx = context.WithValue(ctx, turnservice.BudgetKey, "low")
	}
	resp, err := h.orchestrator.SubmitTurn(ctx, req)
	if errors.Is(err, domain.ErrSceneChanged) {
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}
