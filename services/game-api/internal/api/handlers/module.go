package handlers

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/moduleloader"
)

type ModuleHandler struct {
	loader *moduleloader.Loader
}

func NewModuleHandler(loader *moduleloader.Loader) *ModuleHandler {
	return &ModuleHandler{loader: loader}
}

func (h *ModuleHandler) Import(c *gin.Context) {
	var mod domain.Module
	if err := c.ShouldBindJSON(&mod); err != nil {
		log.Printf("module import: JSON bind error: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON: " + err.Error()})
		return
	}
	log.Printf("module import: title=%q scenes=%d chars=%d", mod.Campaign.Title, len(mod.Scenes), len(mod.CharacterTemplates))
	result, err := h.loader.Import(c.Request.Context(), &mod)
	if err != nil {
		log.Printf("module import: loader error: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, result)
}
