package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
)

// Auth store: API keys saved by `gif auth login`, kept OUT of the workspace
// (user config dir, mode 0600 where the OS supports it). Env vars always
// take precedence over the store; see llm.KeySource for the full order:
// GIF_LLM_API_KEY > provider env var > auth store.

// Dir returns the GIF user-config directory (GIF_CONFIG_DIR override, else
// <UserConfigDir>/gif). Tests point GIF_CONFIG_DIR at a temp dir.
func Dir() string {
	if v := os.Getenv("GIF_CONFIG_DIR"); v != "" {
		return v
	}
	d, err := os.UserConfigDir()
	if err != nil || d == "" {
		home, _ := os.UserHomeDir()
		return filepath.Join(home, ".config", "gif")
	}
	return filepath.Join(d, "gif")
}

// AuthPath is the auth.json file location.
func AuthPath() string { return filepath.Join(Dir(), "auth.json") }

// LoadAuth reads the whole auth store (missing file = empty).
func LoadAuth() map[string]string {
	data, err := os.ReadFile(AuthPath())
	if err != nil {
		return map[string]string{}
	}
	var m map[string]string
	if json.Unmarshal(data, &m) != nil || m == nil {
		return map[string]string{}
	}
	return m
}

// AuthKey returns the stored key for a canonical provider name, or "".
func AuthKey(provider string) string { return LoadAuth()[provider] }

// AuthProviders lists providers with a stored key (sorted).
func AuthProviders() []string {
	m := LoadAuth()
	var out []string
	for k, v := range m {
		if v != "" {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}

// SaveAuthKey stores (or replaces) a provider key with 0600 permissions.
func SaveAuthKey(provider, key string) error {
	if err := os.MkdirAll(Dir(), 0o700); err != nil {
		return err
	}
	m := LoadAuth()
	m[provider] = key
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(AuthPath(), data, 0o600)
}

// DeleteAuthKey removes a provider key; reports whether one existed.
func DeleteAuthKey(provider string) (bool, error) {
	m := LoadAuth()
	if _, ok := m[provider]; !ok {
		return false, nil
	}
	delete(m, provider)
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return false, err
	}
	if err := os.WriteFile(AuthPath(), data, 0o600); err != nil {
		return false, err
	}
	return true, nil
}
