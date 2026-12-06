package llm

import (
	"fmt"
	"os"
	"strings"
)

// Provider describes an OpenAI-compatible chat endpoint. Almost every
// current vendor (US frontier, China open tier, France/EU, India, and
// OpenAI-compatible aggregators/local runtimes) exposes /chat/completions
// with the same request shape, so one HTTPClient serves them all.
type Provider struct {
	Name      string   // canonical id used with -provider
	Label     string   // display name
	Region    string   // US / China / France-EU / India / Global / Local
	BaseURL   string   // OpenAI-compatible base (no /chat/completions suffix)
	KeyEnvs   []string // env vars checked in order for the API key
	KeyNeeded bool
	Notes     string
}

// Providers is the built-in registry. Override any BaseURL with
// GIF_LLM_BASE_URL; override the key with GIF_LLM_API_KEY.
var Providers = []Provider{
	{"openai", "OpenAI", "USA", "https://api.openai.com/v1", []string{"OPENAI_API_KEY"}, true, "GPT frontier + Codex-class models"},
	{"openrouter", "OpenRouter", "USA (aggregator)", "https://openrouter.ai/api/v1", []string{"OPENROUTER_API_KEY"}, true, "One key, hundreds of models incl. China/EU open weights"},
	{"anthropic", "Anthropic Claude", "USA", "https://api.anthropic.com/v1", []string{"ANTHROPIC_API_KEY"}, true, "Via Anthropic's OpenAI-compatible endpoint"},
	{"google", "Google Gemini", "USA", "https://generativelanguage.googleapis.com/v1beta/openai", []string{"GEMINI_API_KEY", "GOOGLE_API_KEY"}, true, "Gemini via OpenAI-compatible endpoint"},
	{"xai", "xAI Grok", "USA", "https://api.x-ai.com/v1", []string{"XAI_API_KEY"}, true, "Grok models"},
	{"groq", "Groq", "USA (inference)", "https://api.groq.com/openai/v1", []string{"GROQ_API_KEY"}, true, "Very fast inference, open models"},
	{"mistral", "Mistral AI", "France / EU", "https://api.mistral.ai/v1", []string{"MISTRAL_API_KEY"}, true, "Codestral/Devstral (France), EU sovereign option"},
	{"deepseek", "DeepSeek", "China", "https://api.deepseek.com", []string{"DEEPSEEK_API_KEY"}, true, "Cheap strong coder models"},
	{"qwen", "Alibaba Qwen", "China", "https://dashscope-intl.aliyuncs.com/compatible-mode/v1", []string{"DASHSCOPE_API_KEY", "QWEN_API_KEY"}, true, "Qwen-Coder family; intl endpoint shown"},
	{"glm", "Zhipu GLM", "China", "https://open.bigmodel.cn/api/paas/v4", []string{"ZHIPU_API_KEY", "GLM_API_KEY"}, true, "GLM coder/agent models"},
	{"kimi", "Moonshot Kimi", "China", "https://api.moonshot.ai/v1", []string{"MOONSHOT_API_KEY", "KIMI_API_KEY"}, true, "Kimi long-context models"},
	{"sarvam", "Sarvam AI", "India", "https://api.sarvam.ai/v1", []string{"SARVAM_API_KEY"}, true, "Indian sovereign models; also GIF's Hindi/Indian-language TTS+STT default"},
	{"ollama", "Ollama (local)", "Local", "http://localhost:11434/v1", nil, false, "Local models, no key"},
	{"lmstudio", "LM Studio (local)", "Local", "http://localhost:1234/v1", nil, false, "Local models, no key"},
	{"custom", "Custom OpenAI-compatible", "Any", "", []string{"OPENAI_API_KEY"}, false, "Any base URL via GIF_LLM_BASE_URL"},
}

var aliases = map[string]string{
	"gpt": "openai", "chatgpt": "openai",
	"claude": "anthropic",
	"gemini": "google", "google-gemini": "google",
	"grok":      "xai",
	"dashscope": "qwen", "alibaba": "qwen",
	"zhipu":     "glm",
	"moonshot":  "kimi",
	"mistralai": "mistral",
	"local":     "ollama",
}

// Lookup finds a built-in provider by canonical name or alias.
func Lookup(name string) (Provider, bool) {
	n := strings.ToLower(strings.TrimSpace(name))
	if canon, ok := aliases[n]; ok {
		n = canon
	}
	for _, p := range Providers {
		if p.Name == n {
			return p, true
		}
	}
	return Provider{}, false
}

func providerKey(p Provider) string {
	if v := os.Getenv("GIF_LLM_API_KEY"); v != "" {
		return v
	}
	for _, e := range p.KeyEnvs {
		if v := os.Getenv(e); v != "" {
			return v
		}
	}
	return ""
}

// ResolveClient builds an HTTPClient for providerName (or GIF_PROVIDER env),
// a model, with explicit base/key overrides taking precedence. An entirely
// custom endpoint works via GIF_LLM_BASE_URL + GIF_LLM_MODEL.
func ResolveClient(providerName, model string) (*HTTPClient, Provider, error) {
	if providerName == "" {
		providerName = os.Getenv("GIF_PROVIDER")
	}
	if providerName == "" {
		providerName = "openai"
	}
	p, ok := Lookup(providerName)
	if !ok {
		return nil, p, fmt.Errorf("unknown provider %q (try: gif providers)", providerName)
	}
	base := os.Getenv("GIF_LLM_BASE_URL")
	if base == "" {
		base = p.BaseURL
		if p.Name == "ollama" {
			if h := os.Getenv("OLLAMA_HOST"); h != "" {
				if compat, _, err := ollamaBases(h); err == nil {
					base = compat
				}
			}
		}
	}
	if base == "" {
		return nil, p, fmt.Errorf("provider %s has no base URL: set GIF_LLM_BASE_URL", p.Name)
	}
	key := providerKey(p)
	if p.KeyNeeded && key == "" && base == p.BaseURL {
		return nil, p, fmt.Errorf("no API key for %s: set %s (or GIF_LLM_API_KEY)", p.Label, strings.Join(p.KeyEnvs, " or "))
	}
	c := &HTTPClient{BaseURL: base, APIKey: key, Model: model}
	if p.Name == "openrouter" {
		c.Headers = map[string]string{"X-Title": "GIF coding agent"}
	}
	return c, p, nil
}
