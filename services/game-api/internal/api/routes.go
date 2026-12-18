package api

import (
	"log"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/api/handlers"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/api/middleware"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/config"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/repository/postgres"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/adjudication"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/combat"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/decision"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/decision/adjudicate"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/gmchat"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/inquiry"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/intent"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/llm"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/memory"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/moduleloader"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/narration"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/state"
	turnservice "github.com/tedmccormick/referee-loop/services/game-api/internal/services/turn"
)

func SetupRouter(pool *pgxpool.Pool, cfg config.Config) *gin.Engine {
	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Content-Type", "Authorization"},
		AllowCredentials: true,
	}))

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	campaignRepo := postgres.NewCampaignRepo(pool)
	charRepo := postgres.NewCharacterRepo(pool)
	sceneRepo := postgres.NewSceneRepo(pool)
	entityRepo := postgres.NewEntityRepo(pool)
	turnRepo := postgres.NewTurnRepo(pool)
	messageRepo := postgres.NewMessageRepo(pool)
	eventRepo := postgres.NewEventRepo(pool)
	memoryRepo := postgres.NewMemoryRepo(pool)
	contractRepo := postgres.NewContractRepo(pool)
	usageRepo := postgres.NewUsageRepo(pool)

	orchestrator := &turnservice.Orchestrator{
		TurnRepo:     turnRepo,
		MessageRepo:  messageRepo,
		EventRepo:    eventRepo,
		SceneRepo:    sceneRepo,
		CharRepo:     charRepo,
		EntityRepo:   entityRepo,
		MemoryRepo:   memoryRepo,
		ContractRepo: contractRepo,
		UsageRepo:    usageRepo,
		Mutator:      state.NewMutator(sceneRepo, charRepo, entityRepo),
		Combat:       combat.NewService(entityRepo, sceneRepo, charRepo, eventRepo),
	}

	// Build LLM provider chain: google → anthropic → openai
	// If LLM_PROVIDER is set explicitly, use only that one.
	// Otherwise, build a fallback chain from all available keys.
	log.Printf("LLM config: provider=%q, google_key=%v, anthropic_key=%v, openai_key=%v, model=%q",
		cfg.LLMProvider, cfg.GoogleKey != "", cfg.AnthropicKey != "", cfg.OpenAIKey != "", cfg.LLMModel)
	var provider llm.Provider
	if cfg.LLMProvider != "" {
		var key string
		switch cfg.LLMProvider {
		case "google":
			key = cfg.GoogleKey
		case "anthropic":
			key = cfg.AnthropicKey
		case "openai":
			key = cfg.OpenAIKey
		case "deepseek":
			key = cfg.DeepSeekKey
		case "bedrock":
			if cfg.BedrockEnabled {
				key = "bedrock"
			}
		}
		if key != "" {
			p, err := llm.NewProvider(llm.Config{Provider: cfg.LLMProvider, APIKey: key, Model: cfg.LLMModel})
			if err != nil {
				log.Printf("WARNING: LLM provider %s init failed: %v — running in stub mode", cfg.LLMProvider, err)
			} else {
				provider = p
			}
		}
	} else {
		var providers []llm.Provider
		if cfg.GoogleKey != "" {
			p, err := llm.NewProvider(llm.Config{Provider: "google", APIKey: cfg.GoogleKey, Model: cfg.LLMModel})
			if err == nil {
				providers = append(providers, p)
			}
		}
		if cfg.AnthropicKey != "" {
			p, err := llm.NewProvider(llm.Config{Provider: "anthropic", APIKey: cfg.AnthropicKey, Model: cfg.LLMModel})
			if err == nil {
				providers = append(providers, p)
			}
		}
		if cfg.OpenAIKey != "" {
			p, err := llm.NewProvider(llm.Config{Provider: "openai", APIKey: cfg.OpenAIKey, Model: cfg.LLMModel})
			if err == nil {
				providers = append(providers, p)
			}
		}
		if cfg.DeepSeekKey != "" {
			p, err := llm.NewProvider(llm.Config{Provider: "deepseek", APIKey: cfg.DeepSeekKey, Model: cfg.LLMModel})
			if err == nil {
				providers = append(providers, p)
			}
		}
		if len(providers) == 1 {
			provider = providers[0]
		} else if len(providers) > 1 {
			provider = llm.NewFallbackProvider(providers...)
		}
	}

	costEventRepo := postgres.NewCostEventRepo(pool)

	// Build named provider map for config-driven routing
	providerMap := make(map[string]llm.Provider)
	if cfg.GoogleKey != "" {
		if p, err := llm.NewProvider(llm.Config{Provider: "google", APIKey: cfg.GoogleKey}); err == nil {
			providerMap["google"] = p
		}
	}
	if cfg.AnthropicKey != "" {
		if p, err := llm.NewProvider(llm.Config{Provider: "anthropic", APIKey: cfg.AnthropicKey}); err == nil {
			providerMap["anthropic"] = p
		}
	}
	if cfg.OpenAIKey != "" {
		if p, err := llm.NewProvider(llm.Config{Provider: "openai", APIKey: cfg.OpenAIKey}); err == nil {
			providerMap["openai"] = p
		}
	}
	if cfg.DeepSeekKey != "" {
		if p, err := llm.NewProvider(llm.Config{Provider: "deepseek", APIKey: cfg.DeepSeekKey}); err == nil {
			providerMap["deepseek"] = p
		}
	}
	if cfg.BedrockEnabled {
		if err := llm.BedrockHealthCheck(""); err == nil {
			providerMap["bedrock"] = llm.NewBedrockProvider("")
			log.Println("AWS Bedrock detected and available")
		} else {
			log.Printf("Bedrock enabled but health check failed: %v", err)
		}
	}
	if err := llm.OllamaHealthCheck(cfg.OllamaURL); err == nil {
		ollamaProvider := llm.NewOllamaProvider(cfg.OllamaURL, "")
		providerMap["ollama"] = ollamaProvider
		defaultModel := "qwen2.5:3b-instruct"
		if cfg.LLMModel != "" && cfg.LLMProvider == "ollama" {
			defaultModel = cfg.LLMModel
		}
		if err := llm.OllamaModelReady(cfg.OllamaURL, defaultModel); err != nil {
			log.Printf("WARNING: Ollama running but model not ready: %v", err)
		} else {
			log.Printf("Ollama detected at %s with model %s", cfg.OllamaURL, defaultModel)
			llm.OllamaWarmup(cfg.OllamaURL, defaultModel)
		}
	}

	routes, _ := config.LoadModelRoutes(cfg.ModelConfigPath)

	var router llm.ModelRouter
	if len(providerMap) > 0 || provider != nil {
		var baseRouter llm.ModelRouter
		if routes != nil && len(providerMap) > 0 {
			baseRouter = llm.NewModelRouter(providerMap, routes, provider)
			log.Printf("Config-driven model router: %d providers, %d routes", len(providerMap), len(routes))
		} else if provider != nil {
			baseRouter = llm.NewDefaultRouter(provider)
		} else {
			// No routes config but we have providers — use the first as default
			for _, p := range providerMap {
				baseRouter = llm.NewDefaultRouter(p)
				break
			}
		}
		if baseRouter != nil {
			router = llm.NewLoggingRouter(baseRouter, costEventRepo)
		}
	}

	if router != nil {
		orchestrator.IntentParser = intent.NewParser(router)
		orchestrator.Adjudicator = adjudication.NewAdjudicator(router)
		orchestrator.Narrator = narration.NewNarrator(router)
		orchestrator.Memory = memory.NewService(router, memoryRepo)
		log.Printf("LLM provider configured: %s", provider.Name())
	} else {
		log.Println("WARNING: No LLM API keys set — running in stub mode")
	}

	configureDecisionEngine(cfg, orchestrator, router, costEventRepo)

	var gmChatService *gmchat.Service
	if router != nil {
		gmChatService = gmchat.NewService(router, memoryRepo, sceneRepo, charRepo)
	}

	var inquiryService *inquiry.Service
	if router != nil {
		inquiryService = inquiry.NewService(router, turnRepo, memoryRepo, sceneRepo, charRepo, messageRepo, contractRepo)
	}

	moduleLoader := moduleloader.NewLoader(pool)

	userRepo := postgres.NewUserRepo(pool)
	sessionRepo := postgres.NewSessionRepo(pool)

	campaignH := handlers.NewCampaignHandler(campaignRepo)
	characterH := handlers.NewCharacterHandler(charRepo)
	sceneH := handlers.NewSceneHandler(sceneRepo)
	turnH := handlers.NewTurnHandler(orchestrator)
	messageH := handlers.NewMessageHandler(messageRepo)
	eventH := handlers.NewEventHandler(eventRepo)
	devH := handlers.NewDevHandler(turnRepo, charRepo, entityRepo, sceneRepo, orchestrator)
	gmChatH := handlers.NewGMChatHandler(gmChatService)
	inquiryH := handlers.NewInquiryHandler(inquiryService, usageRepo)
	contractH := handlers.NewContractHandler(contractRepo)
	costH := handlers.NewCostHandler(costEventRepo)
	authH := handlers.NewAuthHandler(userRepo, sessionRepo)
	moduleH := handlers.NewModuleHandler(moduleLoader)
	adventureGenH := handlers.NewAdventureGenHandler(router)
	usageH := handlers.NewUsageHandler(usageRepo, userRepo)

	optionalAuth := middleware.OptionalAuth(sessionRepo, userRepo)

	api := r.Group("/api")
	{
		// Auth routes (no auth required)
		api.POST("/auth/register", authH.Register)
		api.POST("/auth/login", authH.Login)
		api.POST("/auth/logout", optionalAuth, authH.Logout)
		api.GET("/auth/me", optionalAuth, authH.Me)

		// Public read routes (optional auth attaches user if present)
		api.GET("/campaigns", optionalAuth, campaignH.List)
		api.POST("/campaigns", optionalAuth, campaignH.Create)
		api.GET("/campaigns/:campaignId", campaignH.Get)
		api.POST("/campaigns/:campaignId/restart", optionalAuth, campaignH.Restart)
		api.POST("/modules/import", optionalAuth, moduleH.Import)
		api.POST("/modules/generate", optionalAuth, adventureGenH.Generate)

		api.POST("/campaigns/:campaignId/characters", characterH.Create)
		api.GET("/campaigns/:campaignId/characters", characterH.ListByCampaign)
		api.GET("/characters/:characterId", characterH.Get)

		api.GET("/scenes/:sceneId", sceneH.Get)
		api.GET("/scenes/:sceneId/state", sceneH.GetState)

		actionQuota := middleware.CheckQuota(usageRepo, domain.UsageAdventureAction)
		inquiryQuota := middleware.CheckQuota(usageRepo, domain.UsageDMInquiry)
		api.POST("/turns", optionalAuth, actionQuota, turnH.Submit)
		api.POST("/dm-inquiries", optionalAuth, inquiryQuota, inquiryH.Ask)
		api.GET("/campaigns/:campaignId/contracts", contractH.ListActive)
		api.POST("/gm-chat", optionalAuth, gmChatH.Ask)

		api.GET("/campaigns/:campaignId/messages", messageH.ListByCampaign)
		api.GET("/campaigns/:campaignId/events", eventH.ListByCampaign)

		api.GET("/campaigns/:campaignId/costs", costH.Summary)
		api.GET("/campaigns/:campaignId/costs/events", costH.Events)

		api.GET("/usage", optionalAuth, usageH.Summary)
		api.GET("/usage/history", optionalAuth, usageH.History)

		api.POST("/dev/turns/:turnId/replay", devH.Replay)
		api.POST("/dev/turns/:turnId/rollback", devH.Rollback)
		api.GET("/dev/campaigns/:campaignId/scenes", devH.ListScenes)
		api.PUT("/dev/characters/:characterId/position", devH.MoveCharacter)
		api.PUT("/dev/characters/:characterId/hp", devH.UpdateCharacterHP)
		api.PUT("/dev/entities/:entityId", devH.UpdateEntity)
	}

	return r
}

// configureDecisionEngine wires Jev + the Go adjudicator into the turn
// orchestrator (decision-engine-jev.md). Jev is primary; the constrained LLM
// classifier is the outage fallback when an LLM router exists.
func configureDecisionEngine(cfg config.Config, o *turnservice.Orchestrator, router llm.ModelRouter, costs decision.CostRecorder) {
	o.DecisionEngine = cfg.DecisionEngine
	pol, err := adjudicate.LoadPolicy(cfg.DecisionPolicyPath)
	if err != nil {
		log.Printf("WARNING: decision policy %s unreadable, using defaults: %v", cfg.DecisionPolicyPath, err)
	}
	o.DecisionPolicy = pol
	if cfg.DecisionEngine != turnservice.EngineJev {
		log.Printf("Decision engine: legacy (LLM intent + adjudication)")
		return
	}

	var fallback decision.Decider
	if router != nil {
		fallback = &decision.ClassifierDecider{Classifier: intent.NewParser(router)}
	}
	switch {
	case cfg.JevAPIKey != "":
		o.Decider = &decision.FallbackDecider{
			Primary:   &decision.JevDecider{Client: decision.NewJevClient(cfg.JevAPIKey, cfg.JevModel, cfg.JevBaseURL, costs)},
			Secondary: fallback,
		}
		log.Printf("Decision engine: jev (%s), fallback classifier=%v", cfg.JevModel, fallback != nil)
	case fallback != nil:
		o.Decider = fallback
		log.Printf("WARNING: DECISION_ENGINE=jev but JEV_API_KEY is unset; using the LLM classifier with the Go adjudicator")
	default:
		o.DecisionEngine = turnservice.EngineLegacy
		log.Printf("WARNING: DECISION_ENGINE=jev but neither JEV_API_KEY nor an LLM is configured; decision engine disabled")
	}
}
