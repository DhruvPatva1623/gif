// Package audio provides TTS (speak-out) and STT (dictate-in) for GIF.
//
// Two backends:
//   - OpenAI-compatible /audio/speech + /audio/transcriptions — works with
//     OpenAI, Groq (Whisper), Mistral (Voxtral) and any compatible gateway.
//   - Sarvam (India) — Bulbul TTS / Saarika STT, 22 Indian languages.
//
// Selected by GIF_TTS_PROVIDER / GIF_STT_PROVIDER (default "openai").
// Keys/models/voice come from env (GIF_TTS_MODEL, GIF_STT_MODEL,
// GIF_TTS_VOICE) or the provider's own key env via internal/llm registry.
package audio

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/KunjShah95/gif/internal/llm"
)

// Client is the voice seam. Speak returns audio bytes + file extension.
type Client interface {
	Speak(ctx context.Context, text string) (data []byte, ext string, err error)
	Transcribe(ctx context.Context, audio []byte, filename string) (string, error)
}

// ---- OpenAI-compatible ----

type Compat struct {
	BaseURL  string
	APIKey   string
	TTSModel string // default tts-1
	STTModel string // default whisper-1
	Voice    string // default alloy
	Format   string // default mp3
	Headers  map[string]string
}

func (c *Compat) base() string { return strings.TrimRight(c.BaseURL, "/") }

func (c *Compat) do(req *http.Request) ([]byte, error) {
	if c.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.APIKey)
	}
	for k, v := range c.Headers {
		req.Header.Set(k, v)
	}
	hc := &http.Client{}
	resp, err := hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("audio http %d: %s", resp.StatusCode, trunc(string(body), 400))
	}
	return body, nil
}

func (c *Compat) Speak(ctx context.Context, text string) ([]byte, string, error) {
	model := c.TTSModel
	if model == "" {
		model = "tts-1"
	}
	voice := c.Voice
	if voice == "" {
		voice = "alloy"
	}
	format := c.Format
	if format == "" {
		format = "mp3"
	}
	payload, _ := json.Marshal(map[string]any{
		"model": model, "input": text, "voice": voice, "response_format": format,
	})
	req, err := http.NewRequestWithContext(ctx, "POST", c.base()+"/audio/speech", bytes.NewReader(payload))
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("Content-Type", "application/json")
	data, err := c.do(req)
	return data, format, err
}

func (c *Compat) Transcribe(ctx context.Context, audioBytes []byte, filename string) (string, error) {
	model := c.STTModel
	if model == "" {
		model = "whisper-1"
	}
	if filename == "" {
		filename = "recording.wav"
	}
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	_ = mw.WriteField("model", model)
	fw, err := mw.CreateFormFile("file", filename)
	if err != nil {
		return "", err
	}
	if _, err := fw.Write(audioBytes); err != nil {
		return "", err
	}
	_ = mw.Close()
	req, err := http.NewRequestWithContext(ctx, "POST", c.base()+"/audio/transcriptions", &buf)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	body, err := c.do(req)
	if err != nil {
		return "", err
	}
	var parsed struct {
		Text string `json:"text"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return "", fmt.Errorf("stt decode: %w", err)
	}
	return strings.TrimSpace(parsed.Text), nil
}

// ---- Sarvam (India) ----

type Sarvam struct {
	BaseURL string // default https://api.sarvam.ai
	APIKey  string
	Model   string // TTS model, default bulbul:v2
	Speaker string // default meera
	Lang    string // e.g. en-IN, hi-IN ; default en-IN
}

func (s *Sarvam) base() string {
	b := s.BaseURL
	if b == "" {
		b = "https://api.sarvam.ai"
	}
	return strings.TrimRight(b, "/")
}

func (s *Sarvam) lang() string {
	if s.Lang == "" {
		return "en-IN"
	}
	return s.Lang
}

func (s *Sarvam) Speak(ctx context.Context, text string) ([]byte, string, error) {
	model := s.Model
	if model == "" {
		model = "bulbul:v2"
	}
	speaker := s.Speaker
	if speaker == "" {
		speaker = "meera"
	}
	payload, _ := json.Marshal(map[string]any{
		"inputs": []string{text}, "target_language_code": s.lang(),
		"speaker": speaker, "model": model,
	})
	req, err := http.NewRequestWithContext(ctx, "POST", s.base()+"/text-to-speech", bytes.NewReader(payload))
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("api-subscription-key", s.APIKey)
	resp, err := (&http.Client{}).Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		return nil, "", fmt.Errorf("sarvam tts http %d: %s", resp.StatusCode, trunc(string(body), 400))
	}
	var parsed struct {
		Audios []string `json:"audios"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil || len(parsed.Audios) == 0 {
		return nil, "", fmt.Errorf("sarvam tts: no audio in response: %s", trunc(string(body), 300))
	}
	data, err := base64.StdEncoding.DecodeString(parsed.Audios[0])
	return data, "wav", err
}

func (s *Sarvam) Transcribe(ctx context.Context, audioBytes []byte, filename string) (string, error) {
	if filename == "" {
		filename = "recording.wav"
	}
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	_ = mw.WriteField("language_code", s.lang())
	fw, err := mw.CreateFormFile("file", filename)
	if err != nil {
		return "", err
	}
	if _, err := fw.Write(audioBytes); err != nil {
		return "", err
	}
	_ = mw.Close()
	req, err := http.NewRequestWithContext(ctx, "POST", s.base()+"/speech-to-text", &buf)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("api-subscription-key", s.APIKey)
	resp, err := (&http.Client{Timeout: 2 * time.Minute}).Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		return "", fmt.Errorf("sarvam stt http %d: %s", resp.StatusCode, trunc(string(body), 400))
	}
	var parsed struct {
		Transcript string `json:"transcript"`
		Text       string `json:"text"`
	}
	_ = json.Unmarshal(body, &parsed)
	if parsed.Transcript != "" {
		return strings.TrimSpace(parsed.Transcript), nil
	}
	return strings.TrimSpace(parsed.Text), nil
}

// FromEnv builds a voice client for provider ("openai", "groq", "mistral",
// "sarvam", ...). Empty provider => GIF_TTS_PROVIDER / GIF_STT_PROVIDER env,
// default "openai". Keys reuse the llm provider registry envs.
func FromEnv(provider string) (Client, error) {
	name := strings.ToLower(strings.TrimSpace(provider))
	if name == "" {
		name = "openai"
	}
	if name == "sarvam" {
		return &Sarvam{
			APIKey:  firstEnv("SARVAM_API_KEY", "GIF_LLM_API_KEY"),
			Model:   os.Getenv("GIF_TTS_MODEL"),
			Speaker: os.Getenv("GIF_TTS_SPEAKER"),
			Lang:    os.Getenv("GIF_AUDIO_LANG"),
			BaseURL: stripSuffix(os.Getenv("GIF_SARVAM_BASE_URL"), "/v1"),
		}, nil
	}
	p, ok := llm.Lookup(name)
	if !ok {
		return nil, fmt.Errorf("audio: unknown provider %q (try: gif providers)", provider)
	}
	base := os.Getenv("GIF_LLM_BASE_URL")
	if base == "" {
		base = p.BaseURL
	}
	key := ""
	for _, e := range p.KeyEnvs {
		if v := os.Getenv(e); v != "" {
			key = v
			break
		}
	}
	if key == "" {
		key = os.Getenv("GIF_LLM_API_KEY")
	}
	return &Compat{
		BaseURL:  base,
		APIKey:   key,
		TTSModel: os.Getenv("GIF_TTS_MODEL"),
		STTModel: os.Getenv("GIF_STT_MODEL"),
		Voice:    os.Getenv("GIF_TTS_VOICE"),
		Format:   os.Getenv("GIF_TTS_FORMAT"),
	}, nil
}

func firstEnv(keys ...string) string {
	for _, k := range keys {
		if v := os.Getenv(k); v != "" {
			return v
		}
	}
	return ""
}

func stripSuffix(s, suf string) string { return strings.TrimSuffix(s, suf) }

func trunc(s string, n int) string {
	if len(s) > n {
		return s[:n] + "..."
	}
	return s
}
