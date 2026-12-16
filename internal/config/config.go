// Package config reads and atomically writes Antigravity config.json state
// and parses JSONC manifests.
package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Section names inside config.json.
const (
	SectionSkills    = "skills"
	SectionRules     = "rules"
	SectionPlugins   = "plugins"
	SectionSubagents = "subagents"
)

// GlobalPath returns the global Antigravity config.json path.
func GlobalPath(homeDir string) string {
	return filepath.Join(homeDir, ".gemini", "config", "config.json")
}

// WorkspacePath resolves the active config.json path for a workspace.
func WorkspacePath(workspaceRoot string) string {
	agentsCfg := filepath.Join(workspaceRoot, ".agents", "config.json")
	geminiCfg := filepath.Join(workspaceRoot, ".gemini", "config.json")

	if isRegularFile(agentsCfg) {
		return agentsCfg
	}
	if isRegularFile(geminiCfg) {
		return geminiCfg
	}
	if isDir(filepath.Join(workspaceRoot, ".agents")) {
		return agentsCfg
	}
	if isDir(filepath.Join(workspaceRoot, ".gemini")) {
		return geminiCfg
	}
	return agentsCfg
}

// Read parses a JSON config file into a raw map so unknown keys are preserved.
// Missing or empty files return an empty map.
func Read(path string) (map[string]any, error) {
	info, err := os.Stat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return map[string]any{}, nil
		}
		return nil, err
	}
	if info.IsDir() {
		return nil, fmt.Errorf("config path %q is a directory", path)
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(string(raw)) == "" {
		return map[string]any{}, nil
	}

	var data map[string]any
	if err := json.Unmarshal(raw, &data); err != nil {
		return nil, fmt.Errorf("parse config %q: %w", path, err)
	}
	if data == nil {
		return nil, fmt.Errorf("config %q must be a JSON object", path)
	}
	return data, nil
}

// WriteAtomic writes data as formatted JSON to a sibling temp file at mode 0600,
// fsyncs, and renames it over path.
func WriteAtomic(path string, data map[string]any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}

	encoded, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	encoded = append(encoded, '\n')

	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = tmp.Close()
			_ = os.Remove(tmpName)
		}
	}()

	if _, err := tmp.Write(encoded); err != nil {
		return err
	}
	if err := tmp.Chmod(0o600); err != nil {
		return err
	}
	if err := tmp.Sync(); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		return err
	}
	cleanup = false
	return nil
}

// HasExplicitEnabled checks whether cfg[section][name]["enabled"] is explicitly set.
func HasExplicitEnabled(cfg map[string]any, section, name string) (bool, bool) {
	if cfg == nil {
		return false, false
	}
	secMap, ok := cfg[section].(map[string]any)
	if !ok {
		return false, false
	}
	entry, ok := secMap[name].(map[string]any)
	if !ok {
		return false, false
	}
	enabled, ok := entry["enabled"].(bool)
	if !ok {
		return false, false
	}
	return enabled, true
}

// IsEnabled returns whether name in section is enabled, defaulting to true when omitted.
func IsEnabled(cfg map[string]any, section, name string) bool {
	if enabled, ok := HasExplicitEnabled(cfg, section, name); ok {
		return enabled
	}
	return true
}

// SetEnabled sets enabled on cfg[section][name] while preserving sibling fields.
func SetEnabled(cfg map[string]any, section, name string, enabled bool) {
	secMap, ok := cfg[section].(map[string]any)
	if !ok || secMap == nil {
		secMap = map[string]any{}
		cfg[section] = secMap
	}

	entry, ok := secMap[name].(map[string]any)
	if !ok || entry == nil {
		entry = map[string]any{}
		secMap[name] = entry
	}
	entry["enabled"] = enabled
}

// DeleteEntry removes name from cfg[section] if present, returning true when removed.
func DeleteEntry(cfg map[string]any, section, name string) bool {
	if cfg == nil {
		return false
	}
	secMap, ok := cfg[section].(map[string]any)
	if !ok || secMap == nil {
		return false
	}
	if _, exists := secMap[name]; !exists {
		return false
	}
	delete(secMap, name)
	return true
}

// StripJSONC removes // line comments, /* ... */ block comments, and trailing commas
// outside JSON string literals so JSONC manifests parse with encoding/json.
func StripJSONC(src []byte) []byte {
	var noComments bytes.Buffer
	inString := false
	escaped := false

	for i := 0; i < len(src); i++ {
		c := src[i]
		if inString {
			noComments.WriteByte(c)
			if escaped {
				escaped = false
				continue
			}
			if c == '\\' {
				escaped = true
			} else if c == '"' {
				inString = false
			}
			continue
		}

		if c == '"' {
			inString = true
			noComments.WriteByte(c)
			continue
		}

		if c == '/' && i+1 < len(src) {
			next := src[i+1]
			if next == '/' {
				i += 2
				for i < len(src) && src[i] != '\n' {
					i++
				}
				if i < len(src) && src[i] == '\n' {
					noComments.WriteByte('\n')
				}
				continue
			}
			if next == '*' {
				i += 2
				for i+1 < len(src) && !(src[i] == '*' && src[i+1] == '/') {
					if src[i] == '\n' {
						noComments.WriteByte('\n')
					}
					i++
				}
				i++ // skip '/'
				continue
			}
		}

		noComments.WriteByte(c)
	}

	raw := noComments.Bytes()
	var out bytes.Buffer
	inString = false
	escaped = false

	for i := 0; i < len(raw); i++ {
		c := raw[i]
		if inString {
			out.WriteByte(c)
			if escaped {
				escaped = false
				continue
			}
			if c == '\\' {
				escaped = true
			} else if c == '"' {
				inString = false
			}
			continue
		}

		if c == '"' {
			inString = true
			out.WriteByte(c)
			continue
		}

		if c == ',' {
			j := i + 1
			for j < len(raw) && (raw[j] == ' ' || raw[j] == '\t' || raw[j] == '\n' || raw[j] == '\r') {
				j++
			}
			if j < len(raw) && (raw[j] == '}' || raw[j] == ']') {
				continue
			}
		}

		out.WriteByte(c)
	}

	return out.Bytes()
}

func isRegularFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}
