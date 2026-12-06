package audio

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCompatSpeakAndTranscribe(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/audio/speech", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if !strings.Contains(string(body), "hello") {
			t.Errorf("speech body missing text: %s", body)
		}
		_, _ = w.Write([]byte("FAKE-MP3"))
	})
	mux.HandleFunc("/audio/transcriptions", func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Errorf("multipart: %v", err)
			return
		}
		if r.FormValue("model") != "whisper-1" {
			t.Errorf("model=%q", r.FormValue("model"))
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"text": "fix the tests"})
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	c := &Compat{BaseURL: srv.URL, APIKey: "k"}
	data, ext, err := c.Speak(context.Background(), "hello")
	if err != nil || string(data) != "FAKE-MP3" || ext != "mp3" {
		t.Fatalf("speak: data=%q ext=%q err=%v", data, ext, err)
	}
	text, err := c.Transcribe(context.Background(), []byte("RIFFfake"), "r.wav")
	if err != nil || text != "fix the tests" {
		t.Fatalf("transcribe: %q err=%v", text, err)
	}
}

func TestSarvamSpeakParsesBase64(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/text-to-speech", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("api-subscription-key") == "" {
			t.Error("missing sarvam key header")
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"audios": []string{base64.StdEncoding.EncodeToString([]byte("WAVDATA"))},
		})
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	c := &Sarvam{BaseURL: srv.URL, APIKey: "k"}
	data, ext, err := c.Speak(context.Background(), "namaste")
	if err != nil || string(data) != "WAVDATA" || ext != "wav" {
		t.Fatalf("sarvam speak: %q %q err=%v", data, ext, err)
	}
}
