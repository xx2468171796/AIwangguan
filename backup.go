package main

// Manual backup / restore of the current AI-config state.
// A backup is a single JSON file written to the user's Desktop that snapshots
// the raw contents of every file this tool touches plus the codex env var.
// Restore writes those exact bytes back (or deletes files that were absent),
// so the machine returns to precisely the captured state. Nothing is backed up
// automatically -- the user triggers it from the page.

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const backupPrefix = "AI-Relay-Switcher-Backup-"

func desktopDir() string {
	if d := os.Getenv("RELAY_SWITCHER_DESKTOP"); d != "" { // test override
		return d
	}
	home := homeDir()
	for _, c := range []string{
		filepath.Join(home, "Desktop"),
		filepath.Join(home, "OneDrive", "Desktop"),
	} {
		if fi, err := os.Stat(c); err == nil && fi.IsDir() {
			return c
		}
	}
	return home
}

type backupFile struct {
	Path    string `json:"path"`
	Exists  bool   `json:"exists"`
	Content string `json:"content"`
}

type backupEnv struct {
	Name  string `json:"name"`
	Set   bool   `json:"set"`
	Value string `json:"value"`
}

type backupData struct {
	Tool      string       `json:"tool"`
	CreatedAt string       `json:"created_at"`
	Files     []backupFile `json:"files"`
	Env       []backupEnv  `json:"env"`
}

func snapshotFile(p string) backupFile {
	bf := backupFile{Path: p}
	if b, err := os.ReadFile(p); err == nil {
		bf.Exists = true
		bf.Content = string(b)
	}
	return bf
}

func collectBackup() backupData {
	files := []backupFile{snapshotFile(claudePath()), snapshotFile(codexPath())}
	for _, p := range vscodeSettingsPaths() {
		files = append(files, snapshotFile(p))
	}
	// Only the legacy env var is snapshotted here -- the token used by current
	// configurations already lives inside config.toml, which is captured above.
	ev := backupEnv{Name: codexEnvKey}
	if v := legacyEnvToken(); v != "" {
		ev.Set = true
		ev.Value = v
	}
	return backupData{
		Tool:      "AI-Relay-Switcher",
		CreatedAt: time.Now().Format("2006-01-02 15:04:05"),
		Files:     files,
		Env:       []backupEnv{ev},
	}
}

func doBackup() (string, error) {
	data := collectBackup()
	b, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(desktopDir(), 0o755); err != nil {
		return "", err
	}
	name := backupPrefix + time.Now().Format("20060102-150405") + ".json"
	if err := os.WriteFile(filepath.Join(desktopDir(), name), b, 0o600); err != nil {
		return "", err
	}
	return name, nil
}

type backupItem struct {
	Name      string `json:"name"`
	CreatedAt string `json:"created_at"`
}

func listBackups() []backupItem {
	entries, err := os.ReadDir(desktopDir())
	if err != nil {
		return nil
	}
	var out []backupItem
	for _, e := range entries {
		n := e.Name()
		if e.IsDir() || !strings.HasPrefix(n, backupPrefix) || !strings.HasSuffix(n, ".json") {
			continue
		}
		item := backupItem{Name: n}
		if b, err := os.ReadFile(filepath.Join(desktopDir(), n)); err == nil {
			var d backupData
			if json.Unmarshal(b, &d) == nil {
				item.CreatedAt = d.CreatedAt
			}
		}
		out = append(out, item)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name > out[j].Name }) // newest first
	return out
}

func doRestore(name string) error {
	if name == "" || strings.ContainsAny(name, `/\`) || strings.Contains(name, "..") ||
		!strings.HasPrefix(name, backupPrefix) || !strings.HasSuffix(name, ".json") {
		return errors.New("invalid backup name")
	}
	b, err := os.ReadFile(filepath.Join(desktopDir(), name))
	if err != nil {
		return err
	}
	var data backupData
	if err := json.Unmarshal(b, &data); err != nil {
		return errors.New("backup file is corrupt")
	}
	for _, f := range data.Files {
		if f.Exists {
			if err := os.MkdirAll(filepath.Dir(f.Path), 0o755); err != nil {
				return err
			}
			if err := os.WriteFile(f.Path, []byte(f.Content), 0o600); err != nil {
				return err
			}
		} else {
			_ = os.Remove(f.Path) // was absent when backed up
		}
	}
	for _, ev := range data.Env {
		if ev.Set {
			_ = setUserEnv(ev.Name, ev.Value)
		} else {
			_ = delUserEnv(ev.Name)
		}
	}
	return nil
}
