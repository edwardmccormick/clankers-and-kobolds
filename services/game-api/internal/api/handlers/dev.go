package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/repository"
	turnservice "github.com/tedmccormick/referee-loop/services/game-api/internal/services/turn"
)

type DevHandler struct {
	turnRepo   repository.TurnRepo
	charRepo   repository.CharacterRepo
	entityRepo repository.EntityRepo
	sceneRepo  repository.SceneRepo
	orchestrator *turnservice.Orchestrator
}

func NewDevHandler(turnRepo repository.TurnRepo, charRepo repository.CharacterRepo, entityRepo repository.EntityRepo, sceneRepo repository.SceneRepo, orchestrator *turnservice.Orchestrator) *DevHandler {
	return &DevHandler{turnRepo: turnRepo, charRepo: charRepo, entityRepo: entityRepo, sceneRepo: sceneRepo, orchestrator: orchestrator}
}

func (h *DevHandler) Replay(c *gin.Context) {
	turnID := c.Param("turnId")

	t, err := h.turnRepo.Get(c.Request.Context(), turnID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "turn not found"})
		return
	}

	req := domain.SubmitTurnRequest{
		CampaignID:  t.CampaignID,
		CharacterID: t.CharacterID,
		SceneID:     t.SceneID,
		Say:         t.Say,
		Do:          t.Do,
	}

	resp, err := h.orchestrator.SubmitTurn(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"originalTurnId": turnID,
		"replayTurnId":   resp.TurnID,
		"messages":       resp.Messages,
		"rollEvents":     resp.RollEvents,
		"stateEvents":    resp.StateEvents,
	})
}

func (h *DevHandler) Rollback(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{
		"error":  "rollback requires state snapshot infrastructure not yet built",
		"detail": "To properly rollback, the system needs to store complete scene/character/entity snapshots before each turn, then restore them. This is tracked as future work.",
	})
}

func (h *DevHandler) ListScenes(c *gin.Context) {
	campaignID := c.Param("campaignId")
	scenes, err := h.sceneRepo.ListByCampaign(c.Request.Context(), campaignID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	type sceneInfo struct {
		ID    string `json:"id"`
		Title string `json:"title"`
		Zones []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"zones"`
	}
	var result []sceneInfo
	for _, s := range scenes {
		si := sceneInfo{ID: s.ID, Title: s.Title}
		for _, z := range s.Zones {
			si.Zones = append(si.Zones, struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			}{z.ID, z.Name})
		}
		result = append(result, si)
	}
	c.JSON(http.StatusOK, result)
}

type moveCharRequest struct {
	SceneID string `json:"sceneId"`
	ZoneID  string `json:"zoneId"`
}

func (h *DevHandler) MoveCharacter(c *gin.Context) {
	charID := c.Param("characterId")
	var req moveCharRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	char, err := h.charRepo.Get(c.Request.Context(), charID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "character not found"})
		return
	}

	char.Position.SceneID = req.SceneID
	char.Position.ZoneID = req.ZoneID
	if err := h.charRepo.Update(c.Request.Context(), char); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"position": char.Position})
}

type updateEntityRequest struct {
	Visible     *bool   `json:"visible,omitempty"`
	Disposition *string `json:"disposition,omitempty"`
	HPCurrent   *int    `json:"hpCurrent,omitempty"`
	ZoneID      *string `json:"zoneId,omitempty"`
}

func (h *DevHandler) UpdateEntity(c *gin.Context) {
	entityID := c.Param("entityId")
	var req updateEntityRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ent, err := h.entityRepo.Get(c.Request.Context(), entityID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "entity not found"})
		return
	}

	if req.Visible != nil {
		ent.Visible = *req.Visible
	}
	if req.Disposition != nil {
		ent.Disposition = domain.Disposition(*req.Disposition)
	}
	if req.HPCurrent != nil && ent.HP != nil {
		ent.HP.Current = *req.HPCurrent
	}
	if req.ZoneID != nil {
		ent.CurrentZoneID = *req.ZoneID
	}

	if err := h.entityRepo.Update(c.Request.Context(), ent); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, ent)
}

type updateCharHPRequest struct {
	HPCurrent int `json:"hpCurrent"`
}

func (h *DevHandler) UpdateCharacterHP(c *gin.Context) {
	charID := c.Param("characterId")
	var req updateCharHPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	char, err := h.charRepo.Get(c.Request.Context(), charID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "character not found"})
		return
	}

	char.HP.Current = req.HPCurrent
	if err := h.charRepo.Update(c.Request.Context(), char); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"hp": char.HP})
}
