package relay

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"time"
)

// Config summarizes active voice/LLM keys without leaking secrets.
type Config struct {
	RequestedMode    string
	EffectiveMode    string
	ZeroSecretKey    bool
	WisprConfigured  bool
	OpenAIConfigured bool
	SarvamConfigured bool
	OpenAIKey        string
	WisprKey         string
	SarvamKey        string
}

// DetectConfig reads optional API keys from the environment safely.
func DetectConfig() Config {
	wispr := strings.TrimSpace(os.Getenv("WISPR_FLOW_API_KEY"))
	openai := strings.TrimSpace(os.Getenv("OPENAI_API_KEY"))
	sarvam := strings.TrimSpace(os.Getenv("SARVAM_API_KEY"))
	mode := strings.ToLower(strings.TrimSpace(os.Getenv("VOICE_ENGINE_MODE")))
	if mode == "" {
		mode = "hybrid"
	}

	hasAny := wispr != "" || openai != "" || sarvam != ""
	effective := "zero-key-local-hinglish"
	if hasAny && mode != "mock" {
		effective = "hybrid-cloud-relay"
	}

	return Config{
		RequestedMode:    mode,
		EffectiveMode:    effective,
		ZeroSecretKey:    !hasAny,
		WisprConfigured:  wispr != "",
		OpenAIConfigured: openai != "",
		SarvamConfigured: sarvam != "",
		OpenAIKey:        openai,
		WisprKey:         wispr,
		SarvamKey:        sarvam,
	}
}

// CloudConfiguredMap returns a safe boolean map for frontend badges.
func (c Config) CloudConfiguredMap() map[string]bool {
	return map[string]bool{
		"wisprFlow": c.WisprConfigured,
		"openAI":    c.OpenAIConfigured,
		"sarvamAI":  c.SarvamConfigured,
	}
}

// NormalizeHinglishViaOpenAI optionally refines very noisy Hinglish transcripts when OPENAI_API_KEY is set.
// Always falls back seamlessly to the original text if offline or unconfigured.
func NormalizeHinglishViaOpenAI(ctx context.Context, cfg Config, raw string) (string, string) {
	if cfg.OpenAIKey == "" || cfg.RequestedMode == "mock" || strings.TrimSpace(raw) == "" {
		return raw, cfg.EffectiveMode
	}

	payload := map[string]any{
		"model": "gpt-4o-mini",
		"messages": []map[string]string{
			{
				"role":    "system",
				"content": "Clean Indian Hinglish merchant voice transcript by removing speech fillers while preserving exact party names, quantities, units, product names, GST percentages, and amounts. Return only the cleaned single sentence.",
			},
			{
				"role":    "user",
				"content": raw,
			},
		},
		"temperature": 0,
		"max_tokens":  120,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return raw, cfg.EffectiveMode
	}

	reqCtx, cancel := context.WithTimeout(ctx, 2500*time.Millisecond)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, "https://api.openai.com/v1/chat/completions", bytes.NewReader(body))
	if err != nil {
		return raw, cfg.EffectiveMode
	}
	req.Header.Set("Authorization", "Bearer "+cfg.OpenAIKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := (&http.Client{Timeout: 2500 * time.Millisecond}).Do(req)
	if err != nil {
		return raw, "zero-key-fallback"
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return raw, "zero-key-fallback"
	}

	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil || len(parsed.Choices) == 0 {
		return raw, "zero-key-fallback"
	}
	cleaned := strings.TrimSpace(parsed.Choices[0].Message.Content)
	if cleaned == "" {
		return raw, cfg.EffectiveMode
	}
	return cleaned, "openai-hybrid-relay"
}
