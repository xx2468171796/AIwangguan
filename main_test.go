package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestClaudeApplyReset_PreservesOtherKeys(t *testing.T) {
	home := t.TempDir()
	os.Setenv("RELAY_SWITCHER_HOME", home)
	defer os.Unsetenv("RELAY_SWITCHER_HOME")

	// seed an existing settings.json with unrelated keys
	_ = os.MkdirAll(filepath.Join(home, ".claude"), 0o755)
	seed := `{"theme":"dark","model":"sonnet","env":{"FOO":"bar"}}`
	if err := os.WriteFile(claudePath(), []byte(seed), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := applyClaude("https://relay.test", "sk-secret123456789"); err != nil {
		t.Fatal(err)
	}
	st := claudeStatus()
	if !st.Active || st.BaseURL != "https://relay.test" {
		t.Fatalf("claude not active after apply: %+v", st)
	}
	b, _ := os.ReadFile(claudePath())
	s := string(b)
	for _, must := range []string{"ANTHROPIC_BASE_URL", "ANTHROPIC_AUTH_TOKEN",
		"CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC", "CLAUDE_CODE_ATTRIBUTION_HEADER",
		`"theme": "dark"`, `"FOO": "bar"`} {
		if !strings.Contains(s, must) {
			t.Errorf("apply result missing %q\n%s", must, s)
		}
	}

	if err := resetClaude(); err != nil {
		t.Fatal(err)
	}
	st = claudeStatus()
	if st.Active {
		t.Errorf("claude still active after reset: %+v", st)
	}
	b, _ = os.ReadFile(claudePath())
	s = string(b)
	if strings.Contains(s, "ANTHROPIC_BASE_URL") {
		t.Errorf("reset left ANTHROPIC_BASE_URL:\n%s", s)
	}
	// unrelated keys must survive reset
	for _, must := range []string{`"theme": "dark"`, `"FOO": "bar"`} {
		if !strings.Contains(s, must) {
			t.Errorf("reset destroyed unrelated key %q\n%s", must, s)
		}
	}
}

func TestCodexTOML_SurgicalEdit(t *testing.T) {
	home := t.TempDir()
	os.Setenv("RELAY_SWITCHER_HOME", home)
	defer os.Unsetenv("RELAY_SWITCHER_HOME")
	_ = os.MkdirAll(filepath.Join(home, ".codex"), 0o755)

	// realistic existing config with top-level keys + tables we must preserve
	seed := "approval_policy = \"never\"\nmodel = \"gpt-5.6\"\n\n" +
		"[mcp_servers.browser]\ncommand = \"node\"\nargs = [\"x\"]\n\n" +
		"[projects.'d:\\code']\ntrust_level = \"trusted\"\n"
	if err := os.WriteFile(codexPath(), []byte(seed), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := applyCodex("https://relay.test/v1", "sk-codexkey0123456789"); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(codexPath())
	s := string(b)
	for _, must := range []string{
		"model_provider = \"sub2api\"",
		"service_tier = \"fast\"",
		"[model_providers.sub2api]",
		"base_url = \"https://relay.test/v1\"",
		"wire_api = \"responses\"",
		// the token is inline, so a running VS Code picks it up without a restart
		"[model_providers.sub2api.http_headers]",
		"Authorization = \"Bearer sk-codexkey0123456789\"",
		// preserved:
		"[mcp_servers.browser]", "approval_policy = \"never\"", "trust_level = \"trusted\"",
	} {
		if !strings.Contains(s, must) {
			t.Errorf("codex apply missing/broke %q\n---\n%s", must, s)
		}
	}
	if strings.Contains(s, "env_key") {
		t.Errorf("codex apply still points at an env var:\n%s", s)
	}
	st := codexStatus()
	if !st.Active || st.BaseURL != "https://relay.test/v1" {
		t.Fatalf("codex status not active: %+v", st)
	}
	if got := currentCodexToken(); got != "sk-codexkey0123456789" {
		t.Errorf("currentCodexToken = %q, want the inline token", got)
	}

	// idempotency: applying again must not duplicate the provider block
	if err := applyCodex("https://relay2.test/v1", "sk-again"); err != nil {
		t.Fatal(err)
	}
	b, _ = os.ReadFile(codexPath())
	s = string(b)
	if strings.Count(s, "[model_providers.sub2api]") != 1 {
		t.Errorf("duplicate provider block after re-apply:\n%s", s)
	}
	if strings.Count(s, "model_provider = \"sub2api\"") != 1 {
		t.Errorf("duplicate model_provider line:\n%s", s)
	}
	if strings.Count(s, "service_tier = \"fast\"") != 1 {
		t.Errorf("duplicate or missing fast service tier:\n%s", s)
	}
	if !strings.Contains(s, "base_url = \"https://relay2.test/v1\"") {
		t.Errorf("re-apply did not update base_url:\n%s", s)
	}
	if strings.Count(s, "[model_providers.sub2api.http_headers]") != 1 {
		t.Errorf("duplicate http_headers sub-table after re-apply:\n%s", s)
	}
	if !strings.Contains(s, "Authorization = \"Bearer sk-again\"") {
		t.Errorf("re-apply did not update the token:\n%s", s)
	}

	// a key pasted together with its scheme must not double the prefix
	if err := applyCodex("https://relay2.test/v1", "Bearer sk-pasted"); err != nil {
		t.Fatal(err)
	}
	b, _ = os.ReadFile(codexPath())
	if s = string(b); !strings.Contains(s, "Authorization = \"Bearer sk-pasted\"") {
		t.Errorf("Bearer prefix not normalized:\n%s", s)
	}

	// reset removes our stuff, keeps everything else
	if err := resetCodex(); err != nil {
		t.Fatal(err)
	}
	b, _ = os.ReadFile(codexPath())
	s = string(b)
	if strings.Contains(s, "sub2api") {
		t.Errorf("reset left sub2api traces:\n%s", s)
	}
	for _, must := range []string{"[mcp_servers.browser]", "approval_policy = \"never\"", "trust_level = \"trusted\"", "model = \"gpt-5.6\""} {
		if !strings.Contains(s, must) {
			t.Errorf("reset destroyed %q\n%s", must, s)
		}
	}
	if codexStatus().Active {
		t.Error("codex still active after reset")
	}
}
