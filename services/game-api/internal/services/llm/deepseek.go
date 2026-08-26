package llm

func NewDeepSeekProvider(cfg Config) *OpenAIProvider {
	model := cfg.Model
	if model == "" {
		model = "deepseek-v4-flash"
	}
	return &OpenAIProvider{
		apiKey:  cfg.APIKey,
		model:   model,
		config:  cfg,
		baseURL: "https://api.deepseek.com",
		name:    "deepseek",
	}
}
