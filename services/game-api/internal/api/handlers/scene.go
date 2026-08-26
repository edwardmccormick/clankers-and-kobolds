package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/repository"
)

type SceneHandler struct {
	repo repository.SceneRepo
}

func NewSceneHandler(repo repository.SceneRepo) *SceneHandler {
	return &SceneHandler{repo: repo}
}

func (h *SceneHandler) Get(c *gin.Context) {
	id := c.Param("sceneId")
	scene, err := h.repo.Get(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "scene not found"})
		return
	}
	c.JSON(http.StatusOK, scene)
}

type SceneStateResponse struct {
	SceneID       string `json:"sceneId"`
	Title         string `json:"title"`
	CurrentZone   string `json:"currentZone"`
	VisibleFacts  []string `json:"visibleFacts"`
	ZoneCount     int    `json:"zoneCount"`
	EntityCount   int    `json:"entityCount"`
	ObjectCount   int    `json:"objectCount"`
}

func (h *SceneHandler) GetState(c *gin.Context) {
	id := c.Param("sceneId")
	scene, err := h.repo.Get(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "scene not found"})
		return
	}
	c.JSON(http.StatusOK, SceneStateResponse{
		SceneID:      scene.ID,
		Title:        scene.Title,
		VisibleFacts: scene.VisibleFacts,
		ZoneCount:    len(scene.Zones),
		EntityCount:  len(scene.Entities),
		ObjectCount:  len(scene.Objects),
	})
}
