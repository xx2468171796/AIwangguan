package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBackupRestore_RoundTrip(t *testing.T) {
	home := t.TempDir()
	appdata := t.TempDir()
	desktop := t.TempDir()
	os.Setenv("RELAY_SWITCHER_HOME", home)
	os.Setenv("APPDATA", appdata)
	os.Setenv("RELAY_SWITCHER_DESKTOP", desktop)
	defer func() {
		os.Unsetenv("RELAY_SWITCHER_HOME")
		os.Unsetenv("APPDATA")
		os.Unsetenv("RELAY_SWITCHER_DESKTOP")
	}()

	// seed a known state
	_ = os.MkdirAll(filepath.Join(home, ".claude"), 0o755)
	_ = os.MkdirAll(filepath.Join(home, ".codex"), 0o755)
	claudeSeed := `{"env":{"ANTHROPIC_BASE_URL":"https://relay","ANTHROPIC_AUTH_TOKEN":"sk-orig"},"theme":"dark"}`
	if err := os.WriteFile(claudePath(), []byte(claudeSeed), 0o600); err != nil {
		t.Fatal(err)
	}
	codexSeed := "model_provider = \"sub2api\"\n[model_providers.sub2api]\nbase_url = \"https://relay/v1\"\n"
	_ = os.WriteFile(codexPath(), []byte(codexSeed), 0o600)

	// backup the current state
	name, err := doBackup()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(name, backupPrefix) {
		t.Fatalf("bad backup name %q", name)
	}
	if _, err := os.Stat(filepath.Join(desktop, name)); err != nil {
		t.Fatalf("backup not on desktop: %v", err)
	}
	if items := listBackups(); len(items) != 1 || items[0].Name != name {
		t.Fatalf("listBackups wrong: %+v", items)
	}

	// mutate: wipe claude env, delete config.toml
	if err := os.WriteFile(claudePath(), []byte(`{"theme":"dark"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if claudeStatus().Active {
		t.Fatal("claude should be inactive after wipe")
	}
	_ = os.Remove(codexPath())

	// restore
	if err := doRestore(name); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(claudePath())
	if !strings.Contains(string(b), "ANTHROPIC_BASE_URL") || !strings.Contains(string(b), "sk-orig") {
		t.Errorf("claude not restored:\n%s", string(b))
	}
	cb, err := os.ReadFile(codexPath())
	if err != nil || !strings.Contains(string(cb), "model_providers.sub2api") {
		t.Errorf("codex not restored: %v\n%s", err, string(cb))
	}
	if !claudeStatus().Active {
		t.Error("claude should be active again after restore")
	}
}

func TestRestore_RejectsPathTraversal(t *testing.T) {
	os.Setenv("RELAY_SWITCHER_DESKTOP", t.TempDir())
	defer os.Unsetenv("RELAY_SWITCHER_DESKTOP")
	for _, bad := range []string{"../evil.json", "AI-Relay-Switcher-Backup-x/..\\y.json", "random.json", ""} {
		if err := doRestore(bad); err == nil {
			t.Errorf("expected rejection for %q", bad)
		}
	}
}
