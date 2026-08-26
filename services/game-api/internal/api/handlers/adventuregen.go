package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/adventuregen"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/llm"
)

type AdventureGenHandler struct {
	router llm.ModelRouter
}

func NewAdventureGenHandler(router llm.ModelRouter) *AdventureGenHandler {
	return &AdventureGenHandler{router: router}
}

type generateRequest struct {
	Prompt string `json:"prompt" binding:"required"`
}

func (h *AdventureGenHandler) Generate(c *gin.Context) {
	if h.router == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "LLM not configured"})
		return
	}

	var req generateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "prompt is required"})
		return
	}

	c.Writer.Header().Set("Content-Type", "text/event-stream")
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.Header().Set("Connection", "keep-alive")
	c.Writer.Header().Set("X-Accel-Buffering", "no")
	c.Writer.Flush()

	pipeline := adventuregen.NewPipeline(h.router)

	onProgress := func(evt adventuregen.ProgressEvent) {
		data, _ := json.Marshal(evt)
		fmt.Fprintf(c.Writer, "event: progress\ndata: %s\n\n", data)
		c.Writer.Flush()
	}

	mod, err := pipeline.Run(c.Request.Context(), req.Prompt, onProgress)
	if err != nil {
		log.Printf("adventure gen error: %v", err)
		errData, _ := json.Marshal(gin.H{"error": err.Error()})
		fmt.Fprintf(c.Writer, "event: error\ndata: %s\n\n", errData)
		c.Writer.Flush()
		return
	}

	modData, _ := json.Marshal(mod)
	fmt.Fprintf(c.Writer, "event: complete\ndata: %s\n\n", modData)
	c.Writer.Flush()
}
