package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/api/middleware"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/repository"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/inquiry"
)

type InquiryHandler struct {
	service   *inquiry.Service
	usageRepo repository.UsageRepo
}

func NewInquiryHandler(service *inquiry.Service, usageRepo repository.UsageRepo) *InquiryHandler {
	return &InquiryHandler{service: service, usageRepo: usageRepo}
}

func (h *InquiryHandler) Ask(c *gin.Context) {
	if h.service == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "DM inquiries require an LLM provider"})
		return
	}

	var req domain.SubmitDMInquiryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.Question == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "question is required"})
		return
	}

	if user := middleware.GetUser(c); user != nil && h.usageRepo != nil {
		_ = h.usageRepo.Record(c.Request.Context(), &domain.UsageEvent{
			UserID:     user.ID,
			CampaignID: req.CampaignID,
			EventType:  domain.UsageDMInquiry,
			Quantity:   1,
		})
	}

	resp, err := h.service.Ask(c.Request.Context(), req)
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
