// Package a2a implements A2A-lite (doc 03): Agent Cards served at
// /.well-known/agent-card.json and task delegation over HTTP POST /tasks.
// Deliberately the smallest useful slice of the A2A protocol: discovery +
// delegated task + structured result, same semantics as the full spec.
package a2a

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type Skill struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

type Card struct {
	ProtocolVersion string          `json:"protocolVersion"`
	Name            string          `json:"name"`
	Description     string          `json:"description,omitempty"`
	URL             string          `json:"url"`
	Version         string          `json:"version,omitempty"`
	Skills          []Skill         `json:"skills"`
	Capabilities    map[string]bool `json:"capabilities,omitempty"`
}

type TaskRequest struct {
	TaskID string `json:"task_id"`
	Task   string `json:"task"`
}

type Result struct {
	TaskID    string   `json:"task_id"`
	Status    string   `json:"status"` // completed|failed|partial
	Summary   string   `json:"summary,omitempty"`
	Artifacts []string `json:"artifacts,omitempty"`
}

// FetchCard retrieves an agent's card from its base URL.
func FetchCard(ctx context.Context, baseURL string) (Card, error) {
	url := strings.TrimRight(baseURL, "/") + "/.well-known/agent-card.json"
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return Card{}, err
	}
	resp, err := (&http.Client{Timeout: 15 * time.Second}).Do(req)
	if err != nil {
		return Card{}, fmt.Errorf("fetch agent card %s: %w", url, err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		return Card{}, fmt.Errorf("agent card http %d: %s", resp.StatusCode, trunc(string(body), 300))
	}
	var card Card
	if err := json.Unmarshal(body, &card); err != nil {
		return Card{}, fmt.Errorf("decode agent card: %w", err)
	}
	return card, nil
}

// Delegate sends a task to the agent at baseURL and returns its result.
func Delegate(ctx context.Context, baseURL, taskID, task string) (Result, error) {
	payload, _ := json.Marshal(TaskRequest{TaskID: taskID, Task: task})
	url := strings.TrimRight(baseURL, "/") + "/tasks"
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(payload))
	if err != nil {
		return Result{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := (&http.Client{}).Do(req)
	if err != nil {
		return Result{}, fmt.Errorf("delegate to %s: %w", url, err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		return Result{}, fmt.Errorf("delegate http %d: %s", resp.StatusCode, trunc(string(body), 400))
	}
	var res Result
	if err := json.Unmarshal(body, &res); err != nil {
		return Result{}, fmt.Errorf("decode delegate result: %w", err)
	}
	return res, nil
}

type HandlerFunc func(ctx context.Context, taskID, task string) (Result, error)

// NewHandler serves the Agent Card and /tasks delegation endpoint.
func NewHandler(card Card, fn HandlerFunc) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/agent-card.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(card)
	})
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("/tasks", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var treq TaskRequest
		if err := json.NewDecoder(r.Body).Decode(&treq); err != nil || strings.TrimSpace(treq.Task) == "" {
			http.Error(w, "bad task request", http.StatusBadRequest)
			return
		}
		res, err := fn(r.Context(), treq.TaskID, treq.Task)
		w.Header().Set("Content-Type", "application/json")
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			_ = json.NewEncoder(w).Encode(map[string]any{"error": err.Error()})
			return
		}
		_ = json.NewEncoder(w).Encode(res)
	})
	return mux
}

func trunc(s string, n int) string {
	if len(s) > n {
		return s[:n] + "..."
	}
	return s
}
