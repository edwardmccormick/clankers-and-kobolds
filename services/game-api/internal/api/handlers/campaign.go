package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/api/middleware"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/campaignlock"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/repository"
)

type CampaignHandler struct {
	repo repository.CampaignRepo
}

func NewCampaignHandler(repo repository.CampaignRepo) *CampaignHandler {
	return &CampaignHandler{repo: repo}
}

func (h *CampaignHandler) Create(c *gin.Context) {
	var campaign domain.Campaign
	if err := c.ShouldBindJSON(&campaign); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if user := middleware.GetUser(c); user != nil {
		campaign.UserID = user.ID
	}
	if err := h.repo.Create(c.Request.Context(), &campaign); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, campaign)
}

func (h *CampaignHandler) List(c *gin.Context) {
	campaigns, err := h.repo.List(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if campaigns == nil {
		campaigns = []domain.Campaign{}
	}
	c.JSON(http.StatusOK, campaigns)
}

func (h *CampaignHandler) Get(c *gin.Context) {
	id := c.Param("campaignId")
	campaign, err := h.repo.Get(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "campaign not found"})
		return
	}
	c.JSON(http.StatusOK, campaign)
}

// Restart puts the adventure back to the beginning for every character in it.
func (h *CampaignHandler) Restart(c *gin.Context) {
	ctx := c.Request.Context()
	campaign, err := h.repo.Get(ctx, c.Param("campaignId"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "campaign not found"})
		return
	}
	if campaign.UserID != "" {
		if user := middleware.GetUser(c); user == nil || user.ID != campaign.UserID {
			c.JSON(http.StatusForbidden, gin.H{"error": "only the campaign's owner can restart it"})
			return
		}
	}
	// A turn still resolving would save its old state over the fresh world.
	release, err := campaignlock.Acquire(ctx, campaign.ID)
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "a turn is still being resolved, try again"})
		return
	}
	defer release()
	if err := h.repo.Restart(ctx, campaign.ID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}
