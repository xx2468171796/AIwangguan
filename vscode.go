package main

// VS Code integration for the Claude Code extension.
//
// The Claude Code VS Code extension does NOT read ~/.claude/settings.json for its
// login check -- it reads the "claudeCode.environmentVariables" setting in VS Code's
// own user settings.json. So to make the extension use the relay we must edit that
// file too. We do it surgically (touch only our one key) to preserve the user's
// other settings, comments and formatting; if the surgical result would not parse,
// we refuse to write rather than risk corrupting the file.

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

const vscodeKey = "claudeCode.environmentVariables"

// candidate VS Code "User" directories (stable, Insiders, VSCodium) that exist.
func vscodeUserDirs() []string {
	var dirs []string
	var candidates []string
	if appdata := os.Getenv("APPDATA"); appdata != "" {
		for _, name := range []string{"Code", "Code - Insiders", "VSCodium"} {
			candidates = append(candidates, filepath.Join(appdata, name, "User"))
		}
	} else if runtime.GOOS == "darwin" {
		base := filepath.Join(homeDir(), "Library", "Application Support")
		for _, name := range []string{"Code", "Code - Insiders", "VSCodium"} {
			candidates = append(candidates, filepath.Join(base, name, "User"))
		}
	} else {
		base := os.Getenv("XDG_CONFIG_HOME")
		if base == "" {
			base = filepath.Join(homeDir(), ".config")
		}
		for _, name := range []string{"Code", "Code - Insiders", "VSCodium"} {
			candidates = append(candidates, filepath.Join(base, name, "User"))
		}
	}
	for _, d := range candidates {
		if fi, err := os.Stat(d); err == nil && fi.IsDir() {
			dirs = append(dirs, d)
		}
	}
	return dirs
}

func vscodeSettingsPaths() []string {
	var ps []string
	for _, d := range vscodeUserDirs() {
		ps = append(ps, filepath.Join(d, "settings.json"))
	}
	return ps
}

func jstr(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

// the array value we write for claudeCode.environmentVariables
func claudeVSCodeArray(baseURL, token string) string {
	return "[\n" +
		"    { \"name\": \"ANTHROPIC_BASE_URL\", \"value\": " + jstr(baseURL) + " },\n" +
		"    { \"name\": \"ANTHROPIC_AUTH_TOKEN\", \"value\": " + jstr(token) + " },\n" +
		"    { \"name\": \"CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC\", \"value\": \"1\" },\n" +
		"    { \"name\": \"CLAUDE_CODE_ATTRIBUTION_HEADER\", \"value\": \"0\" }\n" +
		"  ]"
}

// ---- tiny string-aware JSON scanners (JSONC tolerant) ----------------------

func jsonSkipWS(s string, i int) int {
	for i < len(s) && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n' || s[i] == '\r') {
		i++
	}
	return i
}

// matchValue returns the index just past a JSON value starting at i (i at first char).
func matchValue(s string, i int) int {
	if i >= len(s) {
		return i
	}
	switch s[i] {
	case '[', '{':
		open := s[i]
		clos := byte(']')
		if open == '{' {
			clos = '}'
		}
		depth, inStr, esc := 0, false, false
		for ; i < len(s); i++ {
			c := s[i]
			if inStr {
				if esc {
					esc = false
				} else if c == '\\' {
					esc = true
				} else if c == '"' {
					inStr = false
				}
				continue
			}
			if c == '"' {
				inStr = true
			} else if c == open {
				depth++
			} else if c == clos {
				depth--
				if depth == 0 {
					return i + 1
				}
			}
		}
		return i
	case '"':
		i++
		esc := false
		for ; i < len(s); i++ {
			c := s[i]
			if esc {
				esc = false
			} else if c == '\\' {
				esc = true
			} else if c == '"' {
				return i + 1
			}
		}
		return i
	default:
		for i < len(s) && s[i] != ',' && s[i] != '}' && s[i] != ']' && s[i] != '\n' {
			i++
		}
		return i
	}
}

// findKey returns the index of the opening quote of "key" used as an object key
// (i.e. followed by optional whitespace and a colon), or -1.
func findKey(s, key string) int {
	needle := "\"" + key + "\""
	from := 0
	for {
		idx := strings.Index(s[from:], needle)
		if idx < 0 {
			return -1
		}
		abs := from + idx
		j := jsonSkipWS(s, abs+len(needle))
		if j < len(s) && s[j] == ':' {
			return abs
		}
		from = abs + len(needle)
	}
}

// setVSCodeKey inserts or replaces our key, preserving the rest of the file.
func setVSCodeKey(raw, arrayJSON string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "{\n  " + jstr(vscodeKey) + ": " + arrayJSON + "\n}\n", nil
	}
	if k := findKey(raw, vscodeKey); k >= 0 {
		// replace existing value
		colon := strings.IndexByte(raw[k:], ':')
		if colon < 0 {
			return "", errors.New("malformed settings.json")
		}
		vStart := jsonSkipWS(raw, k+colon+1)
		vEnd := matchValue(raw, vStart)
		return raw[:vStart] + arrayJSON + raw[vEnd:], nil
	}
	// insert after the first '{'
	brace := strings.IndexByte(raw, '{')
	if brace < 0 {
		return "", errors.New("settings.json has no root object")
	}
	after := jsonSkipWS(raw, brace+1)
	entry := "\n  " + jstr(vscodeKey) + ": " + arrayJSON
	if after < len(raw) && raw[after] == '}' {
		// empty object -> no trailing comma
		return raw[:brace+1] + entry + "\n" + raw[after:], nil
	}
	// non-empty -> comma after our entry, then keep the original content
	// (including its leading newline/indent) so formatting stays clean
	return raw[:brace+1] + entry + "," + raw[brace+1:], nil
}

// delVSCodeKey removes our key and its value plus one adjacent comma.
func delVSCodeKey(raw string) string {
	k := findKey(raw, vscodeKey)
	if k < 0 {
		return raw
	}
	colon := strings.IndexByte(raw[k:], ':')
	if colon < 0 {
		return raw
	}
	vStart := jsonSkipWS(raw, k+colon+1)
	vEnd := matchValue(raw, vStart)
	// consume a trailing comma (and ws) after the value, else a leading comma before the key
	end := vEnd
	e2 := jsonSkipWS(raw, vEnd)
	start := k
	if e2 < len(raw) && raw[e2] == ',' {
		end = e2 + 1
	} else {
		// look backwards for a comma before the key
		p := k - 1
		for p >= 0 && (raw[p] == ' ' || raw[p] == '\t' || raw[p] == '\n' || raw[p] == '\r') {
			p--
		}
		if p >= 0 && raw[p] == ',' {
			start = p
		}
	}
	out := raw[:start] + raw[end:]
	return out
}

// loose JSONC parse used only to validate our edit did not break the file.
func looseParse(raw string) error {
	var m map[string]interface{}
	if json.Unmarshal([]byte(raw), &m) == nil {
		return nil
	}
	if json.Unmarshal([]byte(removeTrailingCommas(stripJSONCComments(raw))), &m) == nil {
		return nil
	}
	return errors.New("not valid JSON/JSONC")
}

func stripJSONCComments(s string) string {
	var b strings.Builder
	inStr, esc := false, false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if inStr {
			b.WriteByte(c)
			if esc {
				esc = false
			} else if c == '\\' {
				esc = true
			} else if c == '"' {
				inStr = false
			}
			continue
		}
		if c == '"' {
			inStr = true
			b.WriteByte(c)
			continue
		}
		if c == '/' && i+1 < len(s) && s[i+1] == '/' {
			for i < len(s) && s[i] != '\n' {
				i++
			}
			if i < len(s) {
				b.WriteByte('\n')
			}
			continue
		}
		if c == '/' && i+1 < len(s) && s[i+1] == '*' {
			i += 2
			for i+1 < len(s) && !(s[i] == '*' && s[i+1] == '/') {
				i++
			}
			i++ // skip the '/'
			continue
		}
		b.WriteByte(c)
	}
	return b.String()
}

func removeTrailingCommas(s string) string {
	var b []byte
	inStr, esc := false, false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if inStr {
			b = append(b, c)
			if esc {
				esc = false
			} else if c == '\\' {
				esc = true
			} else if c == '"' {
				inStr = false
			}
			continue
		}
		if c == '"' {
			inStr = true
			b = append(b, c)
			continue
		}
		if c == ',' {
			j := jsonSkipWS(s, i+1)
			if j < len(s) && (s[j] == '}' || s[j] == ']') {
				continue // drop trailing comma
			}
		}
		b = append(b, c)
	}
	return string(b)
}

// ---- public apply/reset for the VS Code Claude extension --------------------

// returns the list of VS Code variants updated (e.g. ["Code"]) or an error.
func applyClaudeVSCode(baseURL, token string) ([]string, error) {
	var done []string
	for _, p := range vscodeSettingsPaths() {
		raw := ""
		if b, err := os.ReadFile(p); err == nil {
			raw = string(b)
		}
		out, err := setVSCodeKey(raw, claudeVSCodeArray(baseURL, token))
		if err != nil {
			return done, err
		}
		if err := looseParse(out); err != nil {
			return done, errors.New("would corrupt " + p + " (" + err.Error() + "); left unchanged")
		}
		backupOnce(p)
		if err := os.WriteFile(p, []byte(out), 0o600); err != nil {
			return done, err
		}
		done = append(done, filepath.Base(filepath.Dir(filepath.Dir(p))))
	}
	return done, nil
}

func resetClaudeVSCode() ([]string, error) {
	var done []string
	for _, p := range vscodeSettingsPaths() {
		b, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		out := delVSCodeKey(string(b))
		if out == string(b) {
			continue // nothing to remove
		}
		if err := looseParse(out); err != nil {
			return done, errors.New("would corrupt " + p + "; left unchanged")
		}
		backupOnce(p)
		if err := os.WriteFile(p, []byte(out), 0o600); err != nil {
			return done, err
		}
		done = append(done, filepath.Base(filepath.Dir(filepath.Dir(p))))
	}
	return done, nil
}

// vscodeNote returns a small status token the UI localizes.
func vscodeNote(vs []string, err error) string {
	if err != nil {
		return "err:" + err.Error()
	}
	if len(vs) == 0 {
		return "novscode"
	}
	return "ok_vscode"
}

// whether any VS Code settings currently carry our relay key
func claudeVSCodeActive() bool {
	for _, p := range vscodeSettingsPaths() {
		if b, err := os.ReadFile(p); err == nil {
			if findKey(string(b), vscodeKey) >= 0 {
				return true
			}
		}
	}
	return false
}
