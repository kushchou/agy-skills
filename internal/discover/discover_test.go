package discover

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kush-chou/agy-skills/internal/config"
)

func TestDiscoverOfficialSpecCompliance(t *testing.T) {
	home := t.TempDir()
	ws := t.TempDir()
	subCWD := filepath.Join(ws, "services", "api")
	if err := os.MkdirAll(filepath.Join(ws, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(subCWD, 0o755); err != nil {
		t.Fatal(err)
	}

	// 1. Ancestor + versioned + ~/.agents/skills + manifest skills.
	writeSkill(t, filepath.Join(ws, ".agents", "skills", "shared-skill"), `---
name: shared-skill
description: Root workspace skill.
---

# Root
`)
	writeSkill(t, filepath.Join(subCWD, ".agents", "skills", "api-helper"), `---
name: api-helper
description: Subdirectory ancestor skill.
disable-slash-command: true
---

# API Helper
`)
	writeSkill(t, filepath.Join(home, ".gemini", "config", "skills", "shared-skill"), `---
name: shared-skill
description: Global version shadowed by workspace.
---

# Global
`)
	writeSkill(t, filepath.Join(home, ".gemini", "config", "skills", "manual-skill"), `---
name: manual-skill
description: Manual only.
disable-model-invocation: true
---

# Manual
`)
	writeSkill(t, filepath.Join(home, ".agents", "skills", "cross-tool"), `---
name: cross-tool
description: Cross-tool skill in ~/.agents/skills.
---

# Cross Tool
`)
	// Versioned skill: stable beats 2.0.0.
	writeSkill(t, filepath.Join(home, ".gemini", "config", "skills", "ver-pkg", "stable"), `---
name: ver-pkg
description: Stable channel skill.
---

# Stable
`)
	writeSkill(t, filepath.Join(home, ".gemini", "config", "skills", "ver-pkg", "v2.0.0"), `---
name: ver-pkg
description: Newer unstable semver.
---

# v2
`)
	// Manifest skill outside standard dirs.
	writeSkill(t, filepath.Join(ws, "tools", "extra-skills", "custom-tool"), `---
name: custom-tool
description: Loaded via skills.json manifest.
---

# Custom
`)
	writeFile(t, filepath.Join(ws, ".agents", "skills.json"), `{
  "entries": [
    { "path": "tools/extra-skills" }
  ]
}`)

	// 2. Cumulative rules (same filename in workspace & global MUST BOTH stay active),
	// standalone AGENTS.md, and @[label](path) include expansion.
	writeFile(t, filepath.Join(ws, "AGENTS.md"), "Root project guide.\n")
	writeFile(t, filepath.Join(ws, "docs", "inc.md"), "---\nname: ignored\n---\n"+strings.Repeat("Included standard text for @include expansion verification. ", 4)+"\n")
	writeFile(t, filepath.Join(ws, ".agents", "rules", "common.md"), `---
trigger: always_on
description: Workspace rule.
---

Follow @[Shared](../../docs/inc.md).
`)
	writeFile(t, filepath.Join(home, ".gemini", "config", "rules", "common.md"), `---
trigger: always_on
description: Global rule with same filename.
---

Global rules stay active too.
`)
	writeFile(t, filepath.Join(home, ".gemini", "config", "rules", "manual.md"), `---
trigger: manual
description: Manual audit checklist.
---

Checklist body.
`)

	// 3. Agents: flat .md and folder agent.md.
	writeFile(t, filepath.Join(ws, ".agents", "agents", "reviewer.md"), `---
name: reviewer
description: Reviews diffs.
---
`)
	writeFile(t, filepath.Join(home, ".gemini", "config", "agents", "planner", "agent.md"), `---
name: planner
description: Plans work.
---
`)

	// 4. Plugins: JSONC plugin.json with disabled:true, rules, mcp_config, hooks.
	writeFile(t, filepath.Join(home, ".gemini", "config", "plugins", "ship-off", ".antigravity-plugin", "plugin.json"), `{
  // JSONC comment
  "name": "ship-off",
  "disabled": true,
}`)
	writeSkill(t, filepath.Join(home, ".gemini", "config", "plugins", "ship-off", "skills", "off-cmd"), `---
name: off-cmd
description: Off by default.
---
`)

	writeFile(t, filepath.Join(home, ".gemini", "config", "plugins", "demo-plugin", "plugin.json"), `{
  "name": "demo-plugin",
  "displayName": "Demo Plugin",
  "version": "1.2.3",
}`)
	writeFile(t, filepath.Join(home, ".gemini", "config", "plugins", "demo-plugin", "hooks.json"), `{}`)
	writeFile(t, filepath.Join(home, ".gemini", "config", "plugins", "demo-plugin", "mcp_config.json"), `{
  "mcpServers": { "alpha": {}, "beta": {} }
}`)
	writeFile(t, filepath.Join(home, ".gemini", "config", "plugins", "demo-plugin", "rules", "AGENTS.md"), "Plugin rule body.\n")
	writeSkill(t, filepath.Join(home, ".gemini", "config", "plugins", "demo-plugin", "skills", "plugin-tool"), `---
name: plugin-tool
description: A tool inside a plugin.
---
`)

	reg, err := Discover(subCWD, home)
	if err != nil {
		t.Fatalf("Discover failed: %v", err)
	}
	if reg.UseAgyCLI {
		t.Fatal("expected UseAgyCLI=false for temp homeDir")
	}

	// Verify skills discovered & precedence.
	skillsByName := map[string][]Skill{}
	for _, s := range reg.Skills {
		skillsByName[s.Name] = append(skillsByName[s.Name], s)
	}
	for _, expected := range []string{"api-helper", "shared-skill", "custom-tool", "cross-tool", "ver-pkg", "manual-skill"} {
		if len(skillsByName[expected]) == 0 {
			t.Fatalf("missing expected skill %q; got keys=%v", expected, skillsByName)
		}
	}
	if !skillsByName["api-helper"][0].DisableSlashCommand {
		t.Fatal("expected api-helper disable-slash-command=true")
	}
	if skillsByName["ver-pkg"][0].Description != "Stable channel skill." || !skillsByName["ver-pkg"][0].Versioned {
		t.Fatalf("expected ver-pkg to resolve stable channel, got %+v", skillsByName["ver-pkg"][0])
	}
	if skillsByName["manual-skill"][0].IdleTokens != 0 {
		t.Fatalf("expected manual-skill IdleTokens=0, got %d", skillsByName["manual-skill"][0].IdleTokens)
	}

	// Verify cumulative rules (both common.md enabled, neither Overridden).
	commonCount := 0
	var wsCommon Rule
	var sawAgentsMD bool
	for _, r := range reg.Rules {
		if r.Name == "common.md" {
			commonCount++
			if r.Overridden || !r.Enabled {
				t.Fatalf("rules must be cumulative and never Overridden: %+v", r)
			}
			if r.Scope == ScopeWorkspace {
				wsCommon = r
			}
		}
		if r.Name == "AGENTS.md" {
			sawAgentsMD = true
		}
		if r.Name == "manual.md" && r.IdleTokens != 0 {
			t.Fatalf("expected manual rule IdleTokens=0, got %d", r.IdleTokens)
		}
	}
	if commonCount != 2 || !sawAgentsMD {
		t.Fatalf("expected 2 cumulative common.md rules and AGENTS.md; commonCount=%d sawAgentsMD=%v", commonCount, sawAgentsMD)
	}
	if wsCommon.IncludeErr != "" || wsCommon.ExpandedBytes <= wsCommon.SizeBytes {
		t.Fatalf("expected @include expansion on ws common.md, got err=%q size=%d expanded=%d", wsCommon.IncludeErr, wsCommon.SizeBytes, wsCommon.ExpandedBytes)
	}

	// Verify agents.
	if len(reg.Subagents) != 2 {
		t.Fatalf("expected 2 subagents (reviewer + planner), got %+v", reg.Subagents)
	}

	// Verify plugins.
	pluginByID := map[string]Plugin{}
	for _, p := range reg.Plugins {
		pluginByID[p.ID] = p
	}
	if pluginByID["ship-off"].Enabled {
		t.Fatal("expected ship-off with disabled:true in plugin.json to start disabled")
	}
	dp := pluginByID["demo-plugin"]
	if !dp.Enabled || !dp.HasHooks || len(dp.MCPServers) != 2 || dp.RuleCount != 1 {
		t.Fatalf("unexpected demo-plugin metadata: %+v", dp)
	}

	// Verify SetEnabled + Remove fallback to config.json in temp home.
	if _, err := reg.SetEnabled("plugin", "ship-off", "", true); err != nil {
		t.Fatalf("SetEnabled failed: %v", err)
	}
	cfg, err := config.Read(config.GlobalPath(home))
	if err != nil {
		t.Fatal(err)
	}
	if !config.IsEnabled(cfg, config.SectionPlugins, "ship-off") {
		t.Fatal("expected ship-off enabled=true in config.json")
	}
}

func writeSkill(t *testing.T, dir, content string) {
	t.Helper()
	writeFile(t, filepath.Join(dir, "SKILL.md"), content)
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
