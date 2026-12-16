// Package discover performs read-only discovery of Antigravity customizations
// and targeted config.json or agy plugin updates.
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

// Skill represents a standalone, manifest, or plugin-bundled Antigravity skill.
type Skill struct {
	Name                   string `json:"name"`
	DirName                string `json:"dir_name"`
	Description            string `json:"description"`
	Scope                  Scope  `json:"scope"`
	Source                 string `json:"source,omitempty"`
	Path                   string `json:"path"`
	File                   string `json:"file"`
	Plugin                 string `json:"plugin,omitempty"`
	Versioned              bool   `json:"versioned,omitempty"`
	DisableModelInvocation bool   `json:"disable_model_invocation"`
	DisableSlashCommand    bool   `json:"disable_slash_command"`
	Enabled                bool   `json:"enabled"`
	Overridden             bool   `json:"overridden"`
	IdleTokens             int    `json:"idle_tokens"`
	BodyTokens             int    `json:"body_tokens"`
	BodyBytes              int64  `json:"body_bytes"`
	Lines                  int    `json:"lines"`
	SizeBytes              int64  `json:"size_bytes"`
	FrontmatterErr         string `json:"frontmatter_error,omitempty"`
}

// Rule represents a workspace, global, standalone (AGENTS.md/GEMINI.md), or plugin rule.
type Rule struct {
	Name           string `json:"name"`
	Title          string `json:"title"`
	Description    string `json:"description"`
	Trigger        string `json:"trigger"`
	Globs          string `json:"globs,omitempty"`
	Scope          Scope  `json:"scope"`
	Source         string `json:"source,omitempty"`
	Plugin         string `json:"plugin,omitempty"`
	IsModular      bool   `json:"is_modular"`
	IsStandalone   bool   `json:"is_standalone"`
	Path           string `json:"path"`
	Enabled        bool   `json:"enabled"`
	Overridden     bool   `json:"overridden"`
	IdleTokens     int    `json:"idle_tokens"`
	SizeBytes      int64  `json:"size_bytes"`
	ExpandedBytes  int64  `json:"expanded_bytes"`
	FrontmatterErr string `json:"frontmatter_error,omitempty"`
	IncludeErr     string `json:"include_error,omitempty"`
}

// Plugin represents an installed workspace or global Antigravity plugin.
type Plugin struct {
	ID              string     `json:"id"`
	ManifestName    string     `json:"manifest_name"`
	DisplayName     string     `json:"display_name"`
	Version         string     `json:"version"`
	Description     string     `json:"description"`
	Scope           Scope      `json:"scope"`
	Path            string     `json:"path"`
	DefaultDisabled bool       `json:"default_disabled"`
	Enabled         bool       `json:"enabled"`
	Skills          []Skill    `json:"skills"`
	Rules           []Rule     `json:"rules,omitempty"`
	Subagents       []Subagent `json:"subagents,omitempty"`
	AgentCount      int        `json:"agent_count"`
	RuleCount       int        `json:"rule_count"`
	HasHooks        bool       `json:"has_hooks"`
	MCPServers      []string   `json:"mcp_servers,omitempty"`
	IdleTokens      int        `json:"idle_tokens"`
	ManifestErr     string     `json:"manifest_error,omitempty"`
}

// Subagent represents a custom agent/subagent markdown definition.
type Subagent struct {
	Name           string `json:"name"`
	Description    string `json:"description"`
	Model          string `json:"model,omitempty"`
	Scope          Scope  `json:"scope"`
	Plugin         string `json:"plugin,omitempty"`
	Path           string `json:"path"`
	Enabled        bool   `json:"enabled"`
	Overridden     bool   `json:"overridden"`
	IdleTokens     int    `json:"idle_tokens"`
	FrontmatterErr string `json:"frontmatter_error,omitempty"`
}

// Registry holds all discovered customizations for a workspace and home directory.
type Registry struct {
	StartDir        string     `json:"start_dir,omitempty"`
	WorkspaceRoot   string     `json:"workspace_root,omitempty"`
	HomeDir         string     `json:"home_dir"`
	GlobalConfigDir string     `json:"global_config_dir"`
	UseAgyCLI       bool       `json:"use_agy_cli"`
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
