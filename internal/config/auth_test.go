package config

import "testing"

func TestAuthStoreRoundtrip(t *testing.T) {
	t.Setenv("GIF_CONFIG_DIR", t.TempDir())
	if err := SaveAuthKey("deepseek", "sk-test-value"); err != nil {
		t.Fatal(err)
	}
	if got := AuthKey("deepseek"); got != "sk-test-value" {
		t.Fatalf("AuthKey=%q", got)
	}
	if got := AuthProviders(); len(got) != 1 || got[0] != "deepseek" {
		t.Fatalf("AuthProviders=%v", got)
	}
	deleted, err := DeleteAuthKey("deepseek")
	if err != nil || !deleted {
		t.Fatalf("delete: %v err=%v", deleted, err)
	}
	if got := AuthKey("deepseek"); got != "" {
		t.Fatalf("after delete AuthKey=%q", got)
	}
}
