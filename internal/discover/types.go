// Package discover performs read-only discovery of Antigravity customizations
// and targeted config.json or deletion updates.
package discover

import "strings"

// Scope distinguishes project-local and global customizations.
type Scope string

const (
	ScopeWorkspace Scope = "workspace"
	ScopeGlobal    Scope = "global"
)

// Kind identifies a customization type.
type Kind string

const (
	KindSkill    Kind = "skill"
	KindRule     Kind = "rule"
	KindPlugin   Kind = "plugin"
	KindSubagent Kind = "subagent"
)

// Skill represents a standalone or plugin-bundled Antigravity skill.
type Skill struct {
	Name                   string `json:"name"`
	DirName                string `json:"dir_name"`
	Description            string `json:"description"`
	Scope                  Scope  `json:"scope"`
	Path                   string `json:"path"`
	File                   string `json:"file"`
	Plugin                 string `json:"plugin,omitempty"`
	DisableModelInvocation bool   `json:"disable_model_invocation"`
	Enabled                bool   `json:"enabled"`
	Overridden             bool   `json:"overridden"`
	IdleTokens             int    `json:"idle_tokens"`
	BodyTokens             int    `json:"body_tokens"`
	Lines                  int    `json:"lines"`
	SizeBytes              int64  `json:"size_bytes"`
	FrontmatterErr         string `json:"frontmatter_error,omitempty"`
}

// Rule represents a workspace or global rule markdown file.
type Rule struct {
	Name           string `json:"name"`
	Title          string `json:"title"`
	Description    string `json:"description"`
	Trigger        string `json:"trigger"`
	Scope          Scope  `json:"scope"`
	Path           string `json:"path"`
	Enabled        bool   `json:"enabled"`
	Overridden     bool   `json:"overridden"`
	IdleTokens     int    `json:"idle_tokens"`
	SizeBytes      int64  `json:"size_bytes"`
	FrontmatterErr string `json:"frontmatter_error,omitempty"`
}

// Plugin represents an installed plugin under ~/.gemini/config/plugins.
type Plugin struct {
	ID          string  `json:"id"`
	DisplayName string  `json:"display_name"`
	Version     string  `json:"version"`
	Description string  `json:"description"`
	Path        string  `json:"path"`
	Enabled     bool    `json:"enabled"`
	Skills      []Skill `json:"skills"`
	IdleTokens  int     `json:"idle_tokens"`
}

// Subagent represents a custom subagent markdown definition.
type Subagent struct {
	Name           string `json:"name"`
	Description    string `json:"description"`
	Scope          Scope  `json:"scope"`
	Path           string `json:"path"`
	Enabled        bool   `json:"enabled"`
	Overridden     bool   `json:"overridden"`
	IdleTokens     int    `json:"idle_tokens"`
	FrontmatterErr string `json:"frontmatter_error,omitempty"`
}

// Registry holds all discovered customizations for a workspace and home directory.
type Registry struct {
	WorkspaceRoot   string     `json:"workspace_root,omitempty"`
	HomeDir         string     `json:"home_dir"`
	GlobalConfigDir string     `json:"global_config_dir"`
	Skills          []Skill    `json:"skills"`
	Rules           []Rule     `json:"rules"`
	Plugins         []Plugin   `json:"plugins"`
	Subagents       []Subagent `json:"subagents"`
}

// EstimateTokens approximates token count (~4 chars per token).
func EstimateTokens(text string) int {
	if len(text) == 0 {
		return 0
	}
	return (len(text) + 3) / 4
}

func countLines(content string) int {
	if content == "" {
		return 0
	}
	normalized := strings.ReplaceAll(content, "\r\n", "\n")
	lines := strings.Count(normalized, "\n")
	if !strings.HasSuffix(normalized, "\n") {
		lines++
	}
	return lines
}
