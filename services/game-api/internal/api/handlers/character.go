package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/repository"
)

type CharacterHandler struct {
	repo repository.CharacterRepo
}

func NewCharacterHandler(repo repository.CharacterRepo) *CharacterHandler {
	return &CharacterHandler{repo: repo}
}

func (h *CharacterHandler) Create(c *gin.Context) {
	var char domain.PlayerCharacter
	if err := c.ShouldBindJSON(&char); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	char.CampaignID = c.Param("campaignId")
	if err := h.repo.Create(c.Request.Context(), &char); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, char)
}

func (h *CharacterHandler) Get(c *gin.Context) {
	id := c.Param("characterId")
	char, err := h.repo.Get(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "character not found"})
		return
	}
	c.JSON(http.StatusOK, char)
}

func (h *CharacterHandler) ListByCampaign(c *gin.Context) {
	campaignID := c.Param("campaignId")
	chars, err := h.repo.ListByCampaign(c.Request.Context(), campaignID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, chars)
}
