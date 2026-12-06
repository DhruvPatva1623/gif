// Package store persists runs as append-only JSONL under <ws>/.gif/runs/<id>/.
// v1 deliberately uses JSONL instead of SQLite: zero dependencies, and the
// transcript is human-readable in a viva. (SQLite schema in doc 04 is the
// Phase-7 migration target; the event shape already matches it.)
package store

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Store struct {
	Root string // <ws>/.gif/runs
	mu   sync.Mutex
	seq  map[string]int
	// Tap, if set, observes every recorded event (e.g. to mirror policy,
	// checker and checkpoint events into the TUI). Called after the write.
	Tap func(kind string, payload map[string]any)
}

func Open(ws string) (*Store, error) {
	root := filepath.Join(ws, ".gif", "runs")
	if err := os.MkdirAll(root, 0o755); err != nil {
		return nil, err
	}
	return &Store{Root: root, seq: map[string]int{}}, nil
}

func newRunID() string {
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	return time.Now().Format("20060102-150405") + "-" + hex.EncodeToString(b)
}

func (s *Store) NewRun(task string) (string, error) {
	id := newRunID()
	dir := filepath.Join(s.Root, id)
	if err := os.MkdirAll(filepath.Join(dir, "checkpoints"), 0o755); err != nil {
		return "", err
	}
	meta := map[string]any{"run_id": id, "task": task, "started_at": time.Now().UTC().Format(time.RFC3339)}
	data, _ := json.Marshal(meta)
	if err := os.WriteFile(filepath.Join(dir, "meta.json"), data, 0o644); err != nil {
		return "", err
	}
	return id, nil
}

func (s *Store) RunDir(runID string) string { return filepath.Join(s.Root, runID) }

func (s *Store) CheckpointDir(runID string, seq int) string {
	return filepath.Join(s.RunDir(runID), "checkpoints", fmt.Sprintf("%03d", seq))
}

func (s *Store) appendLocked(runID, file string, ev map[string]any) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.seq[runID+file]++
	ev["seq"] = s.seq[runID+file]
	ev["ts"] = time.Now().UTC().Format(time.RFC3339Nano)
	data, err := json.Marshal(redactValue(ev))
	if err != nil {
		return err
	}
	f, err := os.OpenFile(filepath.Join(s.RunDir(runID), file), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.Write(append(data, '\n'))
	return err
}

// Event records a transcript event (llm/tool/heal/system...).
func (s *Store) Event(runID, kind string, payload map[string]any) error {
	ev := map[string]any{"kind": kind, "payload": payload}
	err := s.appendLocked(runID, "events.jsonl", ev)
	if s.Tap != nil {
		s.Tap(kind, payload)
	}
	return err
}

// Audit records a policy decision. Secret redaction happens in guard/tools
// (args here are already the redacted summary passed by the caller).
func (s *Store) Audit(runID, tool, decision, reason string) error {
	return s.appendLocked(runID, "audit.jsonl", map[string]any{
		"tool": tool, "decision": decision, "reason": reason,
	})
}
