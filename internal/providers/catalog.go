// Package providers holds the catalogue of well-known LLM providers and the
// logic to connect one, shared by the TUI picker and the CLI so both stay in
// sync.
package providers

import (
	"os"

	"github.com/enowdev/antares/internal/config"
)

// Info describes a provider users can connect to in one step.
type Info struct {
	ID       string
	Label    string
	Kind     string
	KeyEnv   string
	BaseURL  string
	NeedsKey bool
	Models   []string
}

// contextWindows is the hand-curated escape hatch consulted by metadata.go's
// cascade. Prefer regenerating the models.dev snapshot (make sync-models)
// over adding an entry here; this map is for cases where upstream is missing
// or wrong and cannot wait for a refresh.
var contextWindows = map[string]int{
	// Z.ai GLM — https://docs.z.ai/guides/llm
	// Kept as a reference example. The generated snapshot covers Z.ai too,
	// so these values only win if models.dev regresses.
	"glm-5.2": 1_000_000,
	"glm-4.7": 200_000,
	"glm-4.6": 200_000,
}

// ContextWindow returns the known context window for a model id, walking the
// same cascade as Meta(): hand-curated overrides → generated models.dev
// snapshot → 0 when nothing knows. Callers layer their own user-config
// overrides on top; this function stays package-local by design.
func ContextWindow(model string) int {
	if m, ok := Meta(model); ok {
		return m.ContextWindow
	}
	return 0
}

var catalog = []Info{
	{"anthropic", "Anthropic", "anthropic", "ANTHROPIC_API_KEY", "", true,
		[]string{"claude-opus-5", "claude-sonnet-5", "claude-haiku-4-5"}},
	{"openai", "OpenAI", "openai", "OPENAI_API_KEY", "", true,
		[]string{"gpt-5", "gpt-5-mini", "o4-mini"}},
	{"google", "Google Gemini", "gemini", "GEMINI_API_KEY", "", true,
		[]string{"gemini-2.5-pro", "gemini-2.5-flash"}},
	{"openrouter", "OpenRouter", "openai-compatible", "OPENROUTER_API_KEY", "https://openrouter.ai/api/v1", true,
		[]string{"anthropic/claude-sonnet-5", "openai/gpt-5", "google/gemini-2.5-pro"}},
	{"trustedrouter", "TrustedRouter", "openai-compatible", "TRUSTEDROUTER_API_KEY", "https://api.trustedrouter.com/v1", true,
		[]string{"anthropic/claude-sonnet-5.6", "openai/gpt-6.2-sol", "google/gemini-3.8-flash"}},
	{"martllm", "MartLLM", "openai-compatible", "MARTLLM_API_KEY", "https://api.martllm.com/v1", true,
		[]string{"deepseek/deepseek-chat", "moonshotai/kimi-k2.6", "google/gemini-2.5-pro"}},
	{"groq", "Groq", "openai-compatible", "GROQ_API_KEY", "https://api.groq.com/openai/v1", true,
		[]string{"llama-3.3-70b-versatile", "moonshotai/kimi-k2-instruct"}},
	{"xai", "xAI Grok", "openai-compatible", "XAI_API_KEY", "https://api.x.ai/v1", true,
		[]string{"grok-4", "grok-3-mini"}},
	{"deepseek", "DeepSeek", "openai-compatible", "DEEPSEEK_API_KEY", "https://api.deepseek.com", true,
		[]string{"deepseek-chat", "deepseek-reasoner"}},
	{"zai", "Z.ai GLM (Coding Plan)", "anthropic", "ZAI_API_KEY", "https://api.z.ai/api/anthropic/v1", true,
		[]string{"glm-5.2", "glm-4.7", "glm-4.6"}},
	// OpenCode's /models endpoint is live and unauthenticated, so the picker
	// fetches the current catalogue; these are only the starting suggestions.
	{"opencode", "OpenCode Go (Zen)", "opencode", "OPENCODE_API_KEY", "https://opencode.ai/zen/go/v1", true,
		[]string{"glm-5.2", "kimi-k3", "deepseek-v4-pro", "minimax-m3", "qwen3.8-max"}},
	{"morse", "Morse", "openai-compatible", "MORSE_API_KEY", "https://inference.trymorse.ai/v1", true,
		[]string{"z-ai/glm-5.3-uncensored", "moonshotai/kimi-k3.1-pro-uncensored", "deepseek-ai/deepseek-v4.1-flash-uncensored"}},
	{"infer", "Infer", "openai-compatible", "INFER_API_KEY", "https://infer.flow7.org/v1", true,
		[]string{"infer/claude-sonnet-5-6:low-cost", "infer/gpt-6.3-astra:low-cost", "infer/grok-4.7:low-cost"}},
	{"aiapi-network", "AI API (aiapi.network)", "openai-compatible", "AIAPI_NETWORK_API_KEY", "https://api.aiapi.network/v1", true,
		[]string{"deepseek-v4.1-flash", "glm-5.3-flash", "gpt-6.1-terra"}},
	{"ollama", "Ollama (local)", "openai-compatible", "", "http://localhost:11434/v1", false,
		[]string{"llama3.1", "qwen2.5"}},
}

// Catalog returns the well-known providers, in display order.
func Catalog() []Info { return catalog }

// For looks up a catalogue entry by id.
func For(id string) (Info, bool) {
	for _, p := range catalog {
		if p.ID == id {
			return p, true
		}
	}
	return Info{}, false
}

// Connected reports whether a provider already has a usable credential (an API
// key in config, a set key-env, or being a local provider that needs none).
func Connected(cfg *config.Config, id string) bool {
	info, _ := For(id)
	if info.ID != "" && !info.NeedsKey {
		return true
	}
	if cfg != nil {
		if p, ok := cfg.Providers[id]; ok {
			if p.APIKey != "" {
				return true
			}
			if p.APIKeyEnv != "" && os.Getenv(p.APIKeyEnv) != "" {
				return true
			}
		}
	}
	if info.KeyEnv != "" && os.Getenv(info.KeyEnv) != "" {
		return true
	}
	return false
}

// Connect records credentials (when a key is given) and configures a provider.
// It mutates cfg but does not persist — the caller saves.
func Connect(cfg *config.Config, id, key string) (Info, bool) {
	if cfg.Providers == nil {
		cfg.Providers = map[string]config.Provider{}
	}
	info, known := For(id)
	p := cfg.Providers[id]
	if known {
		if p.Kind == "" {
			p.Kind = info.Kind
		}
		if p.BaseURL == "" {
			p.BaseURL = info.BaseURL
		}
		if p.APIKeyEnv == "" {
			p.APIKeyEnv = info.KeyEnv
		}
		if p.Label == "" {
			p.Label = info.Label
		}
		if len(p.Models) == 0 {
			p.Models = info.Models
		}
		// Record known context windows so the gauge/compaction use the real
		// value (e.g. glm-5.2's 1M) rather than the generic default, and so it
		// is persisted to config for models the provider API cannot report.
		for _, m := range info.Models {
			if w := ContextWindow(m); w > 0 {
				if p.ModelMeta == nil {
					p.ModelMeta = map[string]config.ModelMeta{}
				}
				if p.ModelMeta[m].ContextWindow == 0 {
					p.ModelMeta[m] = config.ModelMeta{ContextWindow: w}
				}
			}
		}
	}
	if key != "" {
		p.APIKey = key
	}
	p.Enabled = true
	cfg.Providers[id] = p
	return info, known
}

// Activate records credentials (when a key is given), makes the provider the
// active one, and points the default model at it when the current one doesn't
// belong to it. It mutates cfg but does not persist — the caller saves.
func Activate(cfg *config.Config, id, key string) {
	_, _ = Connect(cfg, id, key)
	cfg.Model.Provider = id
	p := cfg.Providers[id]
	if !contains(p.Models, cfg.Model.Default) && len(p.Models) > 0 {
		cfg.Model.Default = p.Models[0]
	}
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}
