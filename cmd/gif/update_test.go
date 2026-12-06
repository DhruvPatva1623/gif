package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCompareVersions(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"0.8.0", "0.8.0", 0},
		{"0.10.0", "0.9.9", 1},
		{"0.8.0", "0.8.1", -1},
		{"v1.0.0", "0.99.99", 1},
		{"0.8.0-rc1", "0.8.0", 0},
		{"1", "1.0.0", 0},
	}
	for _, c := range cases {
		if got := compareVersions(c.a, c.b); got != c.want {
			t.Errorf("compareVersions(%q,%q) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
}

func TestLatestRelease(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Error("update check should send a User-Agent")
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"tag_name": "v9.9.9",
			"html_url": "https://example.test/releases/v9.9.9",
		})
	}))
	defer srv.Close()
	old := releaseAPI
	releaseAPI = srv.URL
	defer func() { releaseAPI = old }()

	tag, url, err := latestRelease()
	if err != nil {
		t.Fatal(err)
	}
	if tag != "v9.9.9" || url != "https://example.test/releases/v9.9.9" {
		t.Fatalf("tag=%q url=%q", tag, url)
	}
}

func TestLatestReleaseHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "rate limited", http.StatusForbidden)
	}))
	defer srv.Close()
	old := releaseAPI
	releaseAPI = srv.URL
	defer func() { releaseAPI = old }()
	if _, _, err := latestRelease(); err == nil {
		t.Fatal("expected an HTTP error")
	}
}
