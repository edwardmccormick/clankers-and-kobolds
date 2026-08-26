package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/api/middleware"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/repository"
)

type UsageHandler struct {
	usageRepo repository.UsageRepo
	userRepo  repository.UserRepo
}

func NewUsageHandler(usageRepo repository.UsageRepo, userRepo repository.UserRepo) *UsageHandler {
	return &UsageHandler{usageRepo: usageRepo, userRepo: userRepo}
}

func (h *UsageHandler) Summary(c *gin.Context) {
	user := middleware.GetUser(c)
	if user == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
		return
	}

	counts, err := h.usageRepo.GetDailySummary(c.Request.Context(), user.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	limits := domain.GetPlanLimits(user.Plan)

	c.JSON(http.StatusOK, gin.H{
		"plan":   user.Plan,
		"limits": limits,
		"today":  counts,
	})
}

func (h *UsageHandler) History(c *gin.Context) {
	user := middleware.GetUser(c)
	if user == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
		return
	}

	counts, err := h.usageRepo.GetDailySummary(c.Request.Context(), user.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, counts)
}
