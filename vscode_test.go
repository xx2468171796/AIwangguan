package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func setupVSCode(t *testing.T, initial string) string {
	t.Helper()
	appdata := t.TempDir()
	os.Setenv("APPDATA", appdata)
	t.Cleanup(func() { os.Unsetenv("APPDATA") })
	dir := filepath.Join(appdata, "Code", "User")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, "settings.json")
	if initial != "" {
		if err := os.WriteFile(p, []byte(initial), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return p
}

func TestVSCode_InsertIntoExisting_PreservesAndValid(t *testing.T) {
	// existing settings with a URL containing // (must not be treated as comment)
	// and a trailing comment.
	initial := "{\n  \"editor.fontSize\": 14,\n  \"http.proxy\": \"http://127.0.0.1:7890\" // my proxy\n}\n"
	p := setupVSCode(t, initial)

	vs, err := applyClaudeVSCode("https://relay.example.com", "sk-tok123456789")
	if err != nil {
		t.Fatal(err)
	}
	if len(vs) != 1 || vs[0] != "Code" {
		t.Fatalf("expected [Code], got %v", vs)
	}
	b, _ := os.ReadFile(p)
	s := string(b)
	for _, must := range []string{
		"claudeCode.environmentVariables",
		"ANTHROPIC_BASE_URL", "https://relay.example.com", "ANTHROPIC_AUTH_TOKEN",
		"editor.fontSize", "http://127.0.0.1:7890", // preserved, proxy URL intact
	} {
		if !strings.Contains(s, must) {
			t.Errorf("missing %q after apply:\n%s", must, s)
		}
	}
	if err := looseParse(s); err != nil {
		t.Errorf("result not valid JSONC: %v\n%s", err, s)
	}
	if !claudeVSCodeActive() {
		t.Error("claudeVSCodeActive should be true")
	}

	// re-apply must not duplicate
	if _, err := applyClaudeVSCode("https://relay2/", "sk-new"); err != nil {
		t.Fatal(err)
	}
	b, _ = os.ReadFile(p)
	s = string(b)
	if strings.Count(s, "claudeCode.environmentVariables") != 1 {
		t.Errorf("duplicate key after re-apply:\n%s", s)
	}
	if !strings.Contains(s, "https://relay2/") {
		t.Errorf("value not updated on re-apply:\n%s", s)
	}

	// reset removes only our key
	if _, err := resetClaudeVSCode(); err != nil {
		t.Fatal(err)
	}
	b, _ = os.ReadFile(p)
	s = string(b)
	if strings.Contains(s, "claudeCode.environmentVariables") {
		t.Errorf("key survived reset:\n%s", s)
	}
	for _, must := range []string{"editor.fontSize", "http://127.0.0.1:7890"} {
		if !strings.Contains(s, must) {
			t.Errorf("reset destroyed %q:\n%s", must, s)
		}
	}
	if err := looseParse(s); err != nil {
		t.Errorf("post-reset not valid: %v\n%s", err, s)
	}
}

func TestVSCode_EmptyAndMissingFile(t *testing.T) {
	// empty object
	p := setupVSCode(t, "{}\n")
	if _, err := applyClaudeVSCode("https://r/", "sk-x"); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(p)
	if err := looseParse(string(b)); err != nil {
		t.Errorf("empty-object insert invalid: %v\n%s", err, string(b))
	}
	if !strings.Contains(string(b), "ANTHROPIC_BASE_URL") {
		t.Errorf("insert missing:\n%s", string(b))
	}
}

func TestVSCode_NotInstalled(t *testing.T) {
	appdata := t.TempDir() // no Code/User dir
	os.Setenv("APPDATA", appdata)
	defer os.Unsetenv("APPDATA")
	vs, err := applyClaudeVSCode("https://r/", "sk-x")
	if err != nil {
		t.Fatalf("should not error when VS Code absent: %v", err)
	}
	if len(vs) != 0 {
		t.Errorf("expected no variants, got %v", vs)
	}
	if vscodeNote(vs, err) != "novscode" {
		t.Errorf("expected novscode note")
	}
}
