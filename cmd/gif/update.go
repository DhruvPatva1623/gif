package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// releaseAPI is a variable so tests can point at an httptest server. It is
// only contacted by the explicit `gif update` command.
var releaseAPI = "https://api.github.com/repos/KunjShah95/gif/releases/latest"

// cmdUpdate checks the latest GitHub release against the running version.
// It never installs anything itself: releases are signed and verified by the
// package manager or by the user following the printed URL.
func cmdUpdate(args []string) error {
	fs := flag.NewFlagSet("update", flag.ExitOnError)
	check := fs.Bool("check", false, "only check (same as default); exit 0 when up to date")
	_ = fs.Parse(args)
	_ = check
	tag, url, err := latestRelease()
	if err != nil {
		return err
	}
	latest := strings.TrimPrefix(strings.TrimSpace(tag), "v")
	current := strings.TrimPrefix(strings.TrimSpace(version), "gif ")
	if compareVersions(latest, current) <= 0 {
		fmt.Printf("gif %s is up to date (latest release %s)\n", current, latest)
		return nil
	}
	fmt.Printf("update available: %s -> %s\n%s\n", current, latest, url)
	fmt.Println("install: download the archive for your OS from that page, or run:")
	fmt.Println("  go install github.com/KunjShah95/gif/cmd/gif@latest")
	fmt.Println("Release checksums are signed with cosign (verify the .sigstore.json bundle).")
	return nil
}

func latestRelease() (tag, url string, err error) {
	req, err := http.NewRequest(http.MethodGet, releaseAPI, nil)
	if err != nil {
		return "", "", err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "gif-update-check")
	resp, err := (&http.Client{Timeout: 15 * time.Second}).Do(req)
	if err != nil {
		return "", "", fmt.Errorf("check latest release: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != http.StatusOK {
		return "", "", fmt.Errorf("check latest release: http %d: %s", resp.StatusCode, truncate(string(body), 300))
	}
	var rel struct {
		TagName string `json:"tag_name"`
		HTMLURL string `json:"html_url"`
	}
	if err := json.Unmarshal(body, &rel); err != nil {
		return "", "", fmt.Errorf("decode release: %w", err)
	}
	if rel.TagName == "" {
		return "", "", fmt.Errorf("release response has no tag_name")
	}
	if rel.HTMLURL == "" {
		rel.HTMLURL = "https://github.com/KunjShah95/gif/releases"
	}
	return rel.TagName, rel.HTMLURL, nil
}

// compareVersions compares dotted numeric versions ("0.8.0" vs "0.10.1").
// Non-numeric suffixes (e.g. "-rc1") are ignored; returns -1, 0 or 1.
func compareVersions(a, b string) int {
	pa, pb := versionParts(a), versionParts(b)
	n := max(len(pa), len(pb))
	for i := 0; i < n; i++ {
		var x, y int
		if i < len(pa) {
			x = pa[i]
		}
		if i < len(pb) {
			y = pb[i]
		}
		if x != y {
			if x < y {
				return -1
			}
			return 1
		}
	}
	return 0
}

func versionParts(v string) []int {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	if i := strings.IndexAny(v, "-+"); i >= 0 {
		v = v[:i]
	}
	var out []int
	for _, p := range strings.Split(v, ".") {
		n, err := strconv.Atoi(p)
		if err != nil {
			break
		}
		out = append(out, n)
	}
	return out
}
