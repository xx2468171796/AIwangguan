// AI Relay Switcher
// A tiny zero-dependency desktop tool that points Claude Code and Codex at a
// custom relay (base URL + API key) by editing their local config files, and
// resets them back to the official vendor defaults on demand.
//
// Two "sets":
//  1. Claude Code -> %USERPROFILE%\.claude\settings.json  (env block)
//  2. Codex       -> %USERPROFILE%\.codex\config.toml      (custom model provider)
//
// The console window is the control panel (Start / Stop / Restart / Open browser),
// the actual configuration UI is served in the browser and is fully in English.
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"
)

// ---- Claude Code constants --------------------------------------------------

const (
	claudeKeyBaseURL      = "ANTHROPIC_BASE_URL"
	claudeKeyAuthToken    = "ANTHROPIC_AUTH_TOKEN"
	claudeKeyDisableTraf  = "CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC"
	claudeKeyAttribHeader = "CLAUDE_CODE_ATTRIBUTION_HEADER"
)

// keys we own inside settings.json -> env (removed on reset)
var claudeOwnedKeys = []string{
	claudeKeyBaseURL, claudeKeyAuthToken, claudeKeyDisableTraf, claudeKeyAttribHeader,
}

// ---- Codex constants --------------------------------------------------------

const (
	codexProviderName = "sub2api"   // [model_providers.sub2api]
	codexWireAPI      = "responses" // required since 2026 for Codex custom providers
	// codexEnvKey is the environment variable older versions of this tool used to
	// hold the bearer token. The token now lives inline in config.toml (see
	// applyCodex), because `setx` only affects processes started afterwards --
	// which forced a full VS Code quit before Codex could see a new key. We keep
	// the name around solely to clean up leftovers from those older versions.
	codexEnvKey = "SUB2API_API_KEY"
)

// ---- paths ------------------------------------------------------------------

func homeDir() string {
	if h := os.Getenv("RELAY_SWITCHER_HOME"); h != "" { // test override
		return h
	}
	if runtime.GOOS == "windows" {
		if h := os.Getenv("USERPROFILE"); h != "" {
			return h
		}
	}
	h, _ := os.UserHomeDir()
	return h
}

func claudePath() string { return filepath.Join(homeDir(), ".claude", "settings.json") }
func codexPath() string  { return filepath.Join(homeDir(), ".codex", "config.toml") }

// ---- generic file helpers ---------------------------------------------------

func backupOnce(path string) {
	bak := path + ".relaybak"
	if _, err := os.Stat(bak); err == nil {
		return // keep the very first backup only
	}
	if b, err := os.ReadFile(path); err == nil {
		_ = os.WriteFile(bak, b, 0o600)
	}
}

func ensureDir(path string) error {
	return os.MkdirAll(filepath.Dir(path), 0o755)
}

// ============================================================================
// Claude Code (settings.json)
// ============================================================================

type toolStatus struct {
	Active      bool   `json:"active"`
	BaseURL     string `json:"base_url"`
	TokenMasked string `json:"token_masked"`
	Path        string `json:"path"`
}

func maskToken(t string) string {
	if t == "" {
		return ""
	}
	if len(t) <= 12 {
		return "****"
	}
	return t[:6] + "..." + t[len(t)-4:]
}

func readClaudeSettings() map[string]interface{} {
	m := map[string]interface{}{}
	if b, err := os.ReadFile(claudePath()); err == nil && len(strings.TrimSpace(string(b))) > 0 {
		_ = json.Unmarshal(b, &m) // if corrupt, we start from an empty object
	}
	return m
}

func claudeEnv(m map[string]interface{}) map[string]interface{} {
	if env, ok := m["env"].(map[string]interface{}); ok {
		return env
	}
	return map[string]interface{}{}
}

func claudeStatus() toolStatus {
	m := readClaudeSettings()
	env := claudeEnv(m)
	base, _ := env[claudeKeyBaseURL].(string)
	tok, _ := env[claudeKeyAuthToken].(string)
	return toolStatus{
		Active:      strings.TrimSpace(base) != "",
		BaseURL:     base,
		TokenMasked: maskToken(tok),
		Path:        claudePath(),
	}
}

func applyClaude(baseURL, token string) error {
	if err := ensureDir(claudePath()); err != nil {
		return err
	}
	backupOnce(claudePath())
	m := readClaudeSettings()
	env := claudeEnv(m)
	env[claudeKeyBaseURL] = baseURL
	env[claudeKeyAuthToken] = token
	env[claudeKeyDisableTraf] = "1"
	env[claudeKeyAttribHeader] = "0"
	m["env"] = env
	return writeJSON(claudePath(), m)
}

func resetClaude() error {
	m := readClaudeSettings()
	if env, ok := m["env"].(map[string]interface{}); ok {
		for _, k := range claudeOwnedKeys {
			delete(env, k)
		}
		if len(env) == 0 {
			delete(m, "env")
		} else {
			m["env"] = env
		}
	}
	if _, err := os.Stat(claudePath()); err != nil {
		return nil // nothing to write
	}
	backupOnce(claudePath())
	return writeJSON(claudePath(), m)
}

func writeJSON(path string, m map[string]interface{}) error {
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	return os.WriteFile(path, b, 0o600)
}

// ============================================================================
// Codex (config.toml)  -- surgical text edits, preserving everything else
// ============================================================================

var (
	reModelProvider = regexp.MustCompile(`(?m)^[ \t]*model_provider[ \t]*=.*\r?\n?`)
	reBaseURL       = regexp.MustCompile(`base_url[ \t]*=[ \t]*"([^"]*)"`)
	reAuthHeader    = regexp.MustCompile(`(?m)^[ \t]*Authorization[ \t]*=[ \t]*"Bearer ([^"]*)"`)
)

func readCodexText() string {
	if b, err := os.ReadFile(codexPath()); err == nil {
		return string(b)
	}
	return ""
}

// extractProviderBlock returns the text of the [model_providers.sub2api] table
// *including* its sub-tables (e.g. [model_providers.sub2api.http_headers]),
// from its header line up to (but not including) the next unrelated table
// header or EOF. Sub-tables must be part of the block so that reset removes the
// inline credential too instead of leaving an orphaned header behind.
func extractProviderBlock(text string) string {
	header := "[model_providers." + codexProviderName + "]"
	subPrefix := "[model_providers." + codexProviderName + "."
	lines := strings.Split(text, "\n")
	start := -1
	for i, ln := range lines {
		if strings.TrimSpace(ln) == header {
			start = i
			break
		}
	}
	if start == -1 {
		return ""
	}
	end := len(lines)
	for i := start + 1; i < len(lines); i++ {
		t := strings.TrimSpace(lines[i])
		if !strings.HasPrefix(t, "[") {
			continue
		}
		if strings.HasPrefix(t, subPrefix) { // our own sub-table: keep going
			continue
		}
		end = i
		break
	}
	return strings.Join(lines[start:end], "\n")
}

// removeCodexRelay strips our model_provider line and our provider table.
func removeCodexRelay(text string) string {
	// remove our provider table block
	block := extractProviderBlock(text)
	if block != "" {
		text = strings.Replace(text, block, "", 1)
	}
	// remove any top-level model_provider = "sub2api" line (only ours)
	text = regexp.MustCompile(`(?m)^[ \t]*model_provider[ \t]*=[ \t]*"`+regexp.QuoteMeta(codexProviderName)+`"[ \t]*\r?\n?`).ReplaceAllString(text, "")
	// tidy up excessive blank lines
	text = regexp.MustCompile(`\n{3,}`).ReplaceAllString(text, "\n\n")
	return text
}

func codexStatus() toolStatus {
	text := readCodexText()
	block := extractProviderBlock(text)
	// active only when our provider is selected AND defined
	selected := regexp.MustCompile(`(?m)^[ \t]*model_provider[ \t]*=[ \t]*"` + regexp.QuoteMeta(codexProviderName) + `"`).MatchString(text)
	base := ""
	if block != "" {
		if mm := reBaseURL.FindStringSubmatch(block); mm != nil {
			base = mm[1]
		}
	}
	tokMasked := maskToken(currentCodexToken())
	return toolStatus{
		Active:      selected && block != "",
		BaseURL:     base,
		TokenMasked: tokMasked,
		Path:        codexPath(),
	}
}

func applyCodex(baseURL, token string) error {
	// tolerate a key pasted together with its scheme, so the header we build
	// never ends up as "Bearer Bearer sk-..."
	token = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(token), "Bearer "))
	if err := ensureDir(codexPath()); err != nil {
		return err
	}
	backupOnce(codexPath())
	text := readCodexText()
	text = removeCodexRelay(text) // clean any previous version first
	// Codex expects the catalog tier name "fast" here and maps it to the
	// Responses API value "priority" when sending a request.
	text = regexp.MustCompile(`(?m)^[ \t]*service_tier[ \t]*=.*\r?\n?`).ReplaceAllString(text, "")

	// 1) ensure a top-level model_provider selection at the very top
	//    (TOML requires top-level keys before the first table header)
	sel := "model_provider = \"" + codexProviderName + "\"\nservice_tier = \"fast\"\n"
	text = sel + text

	// 2) append our provider table at the end
	if !strings.HasSuffix(text, "\n") && text != "" {
		text += "\n"
	}
	// The bearer token goes into an http_headers sub-table rather than env_key:
	// config.toml is re-read for every new Codex session, while a user env var
	// written by setx is only inherited by processes started after it, so a
	// running VS Code would keep reporting the key as missing until fully quit.
	block := "" +
		"\n[model_providers." + codexProviderName + "]\n" +
		"name = \"Sub2API Relay\"\n" +
		"base_url = \"" + baseURL + "\"\n" +
		"wire_api = \"" + codexWireAPI + "\"\n" +
		"\n[model_providers." + codexProviderName + ".http_headers]\n" +
		"Authorization = \"Bearer " + tomlEscape(token) + "\"\n"
	text += block

	if err := os.WriteFile(codexPath(), []byte(text), 0o600); err != nil {
		return err
	}
	// 3) drop the env var older versions of this tool used, so a stale key can
	//    never shadow or contradict the one we just wrote.
	return delUserEnv(codexEnvKey)
}

// tomlEscape escapes a value for a TOML basic string.
func tomlEscape(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `"`, `\"`)
	return s
}

func resetCodex() error {
	text := readCodexText()
	if text != "" {
		backupOnce(codexPath())
		text = removeCodexRelay(text)
		if err := os.WriteFile(codexPath(), []byte(text), 0o600); err != nil {
			return err
		}
	}
	return delUserEnv(codexEnvKey)
}

// ============================================================================
// Windows user environment variables (persistent, HKCU\Environment)
// ============================================================================

func setUserEnv(name, val string) error {
	if runtime.GOOS != "windows" {
		return os.Setenv(name, val)
	}
	// setx writes to HKCU\Environment and broadcasts WM_SETTINGCHANGE.
	cmd := exec.Command("setx", name, val)
	cmd.Stdout, cmd.Stderr = nil, nil
	return cmd.Run()
}

func delUserEnv(name string) error {
	if runtime.GOOS != "windows" {
		return os.Unsetenv(name)
	}
	// remove the value; ignore "not found" errors
	cmd := exec.Command("reg", "delete", `HKCU\Environment`, "/v", name, "/f")
	cmd.Stdout, cmd.Stderr = nil, nil
	_ = cmd.Run()
	return nil
}

// currentCodexToken reads the bearer token out of the provider block in
// config.toml, falling back to the environment variable written by older
// versions of this tool so their state is still displayed correctly.
func currentCodexToken() string {
	if block := extractProviderBlock(readCodexText()); block != "" {
		if mm := reAuthHeader.FindStringSubmatch(block); mm != nil {
			return mm[1]
		}
	}
	return legacyEnvToken()
}

// legacyEnvToken reads the persisted user env var via reg query (the process
// environment may be stale). Only older configurations still use it.
func legacyEnvToken() string {
	if runtime.GOOS != "windows" {
		return os.Getenv(codexEnvKey)
	}
	out, err := exec.Command("reg", "query", `HKCU\Environment`, "/v", codexEnvKey).Output()
	if err != nil {
		return os.Getenv(codexEnvKey)
	}
	// output: ...  SUB2API_API_KEY    REG_SZ    sk-xxxx
	fields := strings.Fields(string(out))
	if len(fields) >= 1 {
		return fields[len(fields)-1]
	}
	return ""
}

// ============================================================================
// HTTP server + browser UI
// ============================================================================

type applyReq struct {
	BaseURL string `json:"base_url"`
	Token   string `json:"token"`
}

type apiResp struct {
	OK   bool   `json:"ok"`
	Msg  string `json:"msg"`
	Warn string `json:"warn,omitempty"`
}

func writeAPI(w http.ResponseWriter, ok bool, msg string) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(apiResp{OK: ok, Msg: msg})
}

func writeAPIWarn(w http.ResponseWriter, ok bool, msg, warn string) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(apiResp{OK: ok, Msg: msg, Warn: warn})
}

func buildMux() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(htmlPage))
	})

	mux.HandleFunc("/reward.png", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Cache-Control", "max-age=86400")
		_, _ = w.Write(rewardPNG)
	})

	mux.HandleFunc("/api/status", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"claude": claudeStatus(),
			"codex":  codexStatus(),
		})
	})

	mux.HandleFunc("/api/claude/apply", func(w http.ResponseWriter, r *http.Request) {
		var req applyReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeAPI(w, false, "Bad request")
			return
		}
		req.BaseURL = strings.TrimSpace(req.BaseURL)
		req.Token = strings.TrimSpace(req.Token)
		if req.BaseURL == "" || req.Token == "" {
			writeAPI(w, false, "Base URL and API Key are both required.")
			return
		}
		if err := applyClaude(req.BaseURL, req.Token); err != nil {
			writeAPI(w, false, "Failed: "+err.Error())
			return
		}
		vs, verr := applyClaudeVSCode(req.BaseURL, req.Token)
		writeAPIWarn(w, true, "ok", vscodeNote(vs, verr))
	})

	mux.HandleFunc("/api/claude/reset", func(w http.ResponseWriter, r *http.Request) {
		if err := resetClaude(); err != nil {
			writeAPI(w, false, "Failed: "+err.Error())
			return
		}
		vs, verr := resetClaudeVSCode()
		writeAPIWarn(w, true, "ok", vscodeNote(vs, verr))
	})

	mux.HandleFunc("/api/codex/apply", func(w http.ResponseWriter, r *http.Request) {
		var req applyReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeAPI(w, false, "Bad request")
			return
		}
		req.BaseURL = strings.TrimSpace(req.BaseURL)
		req.Token = strings.TrimSpace(req.Token)
		if req.BaseURL == "" || req.Token == "" {
			writeAPI(w, false, "Base URL and API Key are both required.")
			return
		}
		if err := applyCodex(req.BaseURL, req.Token); err != nil {
			writeAPI(w, false, "Failed: "+err.Error())
			return
		}
		writeAPI(w, true, "Codex is now pointed at your relay. Open a new Codex session to apply.")
	})

	mux.HandleFunc("/api/codex/reset", func(w http.ResponseWriter, r *http.Request) {
		if err := resetCodex(); err != nil {
			writeAPI(w, false, "Failed: "+err.Error())
			return
		}
		writeAPI(w, true, "Codex reset to official OpenAI default. Open a new Codex session to apply.")
	})

	mux.HandleFunc("/api/backup", func(w http.ResponseWriter, r *http.Request) {
		name, err := doBackup()
		if err != nil {
			writeAPI(w, false, err.Error())
			return
		}
		writeAPI(w, true, name)
	})

	mux.HandleFunc("/api/backups", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		items := listBackups()
		if items == nil {
			items = []backupItem{}
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"desktop": desktopDir(), "items": items})
	})

	mux.HandleFunc("/api/restore", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			File string `json:"file"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeAPI(w, false, "Bad request")
			return
		}
		if err := doRestore(strings.TrimSpace(req.File)); err != nil {
			writeAPI(w, false, err.Error())
			return
		}
		writeAPI(w, true, "restored")
	})

	return mux
}

// ---- service supervisor -----------------------------------------------------

type service struct {
	mu      sync.Mutex
	srv     *http.Server
	port    int
	running bool
}

func (s *service) start() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.running {
		return nil
	}
	s.srv = &http.Server{Addr: fmt.Sprintf("127.0.0.1:%d", s.port), Handler: buildMux()}
	ln, err := net.Listen("tcp", s.srv.Addr)
	if err != nil {
		return err
	}
	s.running = true
	go func() { _ = s.srv.Serve(ln) }()
	return nil
}

func (s *service) stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.running {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_ = s.srv.Shutdown(ctx)
	s.running = false
}

func (s *service) restart() error {
	s.stop()
	return s.start()
}

func (s *service) url() string { return fmt.Sprintf("http://127.0.0.1:%d/", s.port) }

func (s *service) isRunning() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.running
}

func openBrowser(url string) {
	if os.Getenv("RELAY_SWITCHER_NOBROWSER") == "1" {
		return
	}
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("cmd", "/c", "start", "", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	_ = cmd.Start()
}

func pickPort() int {
	for p := 8765; p <= 8795; p++ {
		ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", p))
		if err == nil {
			_ = ln.Close()
			return p
		}
	}
	return 8765
}

// ============================================================================
// Console control panel
// ============================================================================

func banner(s *service) {
	state := "STOPPED"
	if s.isRunning() {
		state = "RUNNING"
	}
	fmt.Print("\n")
	fmt.Println("==================================================")
	fmt.Println("        AI 网关切换器  v1.1.1  (Claude Code / Codex)")
	fmt.Println("==================================================")
	fmt.Printf("  Service : %s\n", state)
	fmt.Printf("  Address : %s\n", s.url())
	fmt.Println("--------------------------------------------------")
	fmt.Println("   1) Start service")
	fmt.Println("   2) Stop service")
	fmt.Println("   3) Restart service")
	fmt.Println("   4) Open in browser")
	fmt.Println("   5) Quit")
	fmt.Println("--------------------------------------------------")
	fmt.Print("  Select > ")
}

func main() {
	svc := &service{port: pickPort()}
	if err := svc.start(); err != nil {
		fmt.Println("Failed to start service:", err)
	}
	openBrowser(svc.url())

	sc := bufio.NewScanner(os.Stdin)
	for {
		banner(svc)
		if !sc.Scan() {
			break
		}
		switch strings.TrimSpace(sc.Text()) {
		case "1":
			if err := svc.start(); err != nil {
				fmt.Println("  [!] start failed:", err)
			} else {
				fmt.Println("  [+] service started")
			}
		case "2":
			svc.stop()
			fmt.Println("  [+] service stopped")
		case "3":
			if err := svc.restart(); err != nil {
				fmt.Println("  [!] restart failed:", err)
			} else {
				fmt.Println("  [+] service restarted")
			}
		case "4":
			if !svc.isRunning() {
				_ = svc.start()
			}
			openBrowser(svc.url())
			fmt.Println("  [+] opening browser ...")
		case "5", "q", "Q":
			svc.stop()
			fmt.Println("  bye.")
			return
		default:
			fmt.Println("  [?] enter 1-5")
		}
	}
}
