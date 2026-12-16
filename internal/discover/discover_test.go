package discover

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/kush-chou/agy-skills/internal/config"
)

func TestDiscoverReadOnlyAndConfigJsonContract(t *testing.T) {
	home := t.TempDir()
	ws := t.TempDir()
	if err := os.MkdirAll(filepath.Join(ws, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}

	// Standalone global skills: one auto, one manual (disable-model-invocation: true), one overridden.
	writeSkill(t, filepath.Join(home, ".gemini", "config", "skills", "auto-skill"), `---
name: auto-skill
description: Runs automatically when needed.
---

# Auto Skill
`)
	writeSkill(t, filepath.Join(home, ".gemini", "config", "skills", "manual-skill"), `---
name: manual-skill
description: Manual only skill.
disable-model-invocation: true
---

# Manual Skill
`)
	writeSkill(t, filepath.Join(home, ".gemini", "config", "skills", "shared-skill"), `---
name: shared-skill
description: Global version.
---

# Global
`)
	// Workspace override of shared-skill.
	writeSkill(t, filepath.Join(ws, ".agents", "skills", "shared-skill"), `---
name: shared-skill
description: Workspace version wins.
---

# Workspace
`)

	// Rules: always_on and model_decision.
	writeFile(t, filepath.Join(home, ".gemini", "config", "rules", "plain.md"), `---
name: plain
description: Always on rule.
trigger: always_on
---

Use plain language.
`)
	writeFile(t, filepath.Join(home, ".gemini", "config", "rules", "on-demand.md"), `---
name: on-demand
description: Trigger when testing.
trigger: model_decision
---

Long reference rule body here that should not be counted in full when model_decision.
`)

	// Plugins: one enabled, one disabled via config.json.
	writeFile(t, filepath.Join(home, ".gemini", "config", "plugins", "demo-plugin", "plugin.json"), `{
  "name": "demo-plugin",
  "displayName": "Demo Plugin",
  "version": "1.2.3",
  "description": "Demo plugin"
}`)
	writeSkill(t, filepath.Join(home, ".gemini", "config", "plugins", "demo-plugin", "skills", "plugin-tool"), `---
name: plugin-tool
description: A tool inside a plugin.
---

# Plugin Tool
`)
	writeFile(t, filepath.Join(home, ".gemini", "config", "plugins", "off-plugin", "plugin.json"), `{
  "name": "off-plugin",
  "displayName": "Off Plugin",
  "version": "0.1.0"
}`)
	writeSkill(t, filepath.Join(home, ".gemini", "config", "plugins", "off-plugin", "skills", "off-skill"), `---
name: off-skill
description: Should be inactive when off-plugin is disabled.
---

# Off
`)

	// Global config disables off-plugin and auto-skill, preserving provenance.
	writeFile(t, filepath.Join(home, ".gemini", "config", "config.json"), `{
  "skills": {
    "auto-skill": { "enabled": false }
  },
  "plugins": {
    "demo-plugin": {
      "installProvenance": { "installedAt": "2026-12-10T00:00:00Z" }
    },
    "off-plugin": {
      "enabled": false
    }
  }
}`)

	reg, err := Discover(ws, home)
	if err != nil {
		t.Fatalf("Discover failed: %v", err)
	}

	// Ensure no .disabled directory was created anywhere.
	if _, err := os.Stat(filepath.Join(home, ".gemini", "config", "skills", ".disabled")); !os.IsNotExist(err) {
		t.Fatal("Discover must never create .disabled directories")
	}

	skillMap := map[string][]Skill{}
	for _, s := range reg.Skills {
		skillMap[s.Name] = append(skillMap[s.Name], s)
	}

	if len(skillMap["auto-skill"]) != 1 || skillMap["auto-skill"][0].Enabled {
		t.Fatalf("expected auto-skill to be disabled via config.json, got %+v", skillMap["auto-skill"])
	}
	if len(skillMap["manual-skill"]) != 1 || skillMap["manual-skill"][0].IdleTokens != 0 || !skillMap["manual-skill"][0].DisableModelInvocation {
		t.Fatalf("expected manual-skill to have 0 idle tokens, got %+v", skillMap["manual-skill"])
	}

	var wsShared, glShared *Skill
	for i := range reg.Skills {
		if reg.Skills[i].Name == "shared-skill" {
			if reg.Skills[i].Scope == ScopeWorkspace {
				wsShared = &reg.Skills[i]
			} else {
				glShared = &reg.Skills[i]
			}
		}
	}
	if wsShared == nil || !wsShared.Enabled || wsShared.Overridden {
		t.Fatalf("expected workspace shared-skill active, got %+v", wsShared)
	}
	if glShared == nil || glShared.Enabled || !glShared.Overridden {
		t.Fatalf("expected global shared-skill overridden, got %+v", glShared)
	}

	// Verify SetEnabled updates config.json without moving files on disk.
	if _, err := reg.SetEnabled("plugin", "demo-plugin", "", false); err != nil {
		t.Fatalf("SetEnabled failed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(home, ".gemini", "config", "plugins", "demo-plugin")); err != nil {
		t.Fatalf("expected demo-plugin directory to stay in place: %v", err)
	}
	cfg, err := config.Read(config.GlobalPath(home))
	if err != nil {
		t.Fatal(err)
	}
	if config.IsEnabled(cfg, config.SectionPlugins, "demo-plugin") {
		t.Fatal("expected demo-plugin enabled=false in config.json")
	}

	// Verify Remove deletes folder from disk and removes entry from config.json.
	if _, err := reg.Remove("plugin", "demo-plugin", ""); err != nil {
		t.Fatalf("Remove plugin failed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(home, ".gemini", "config", "plugins", "demo-plugin")); !os.IsNotExist(err) {
		t.Fatal("expected demo-plugin directory to be deleted")
	}
	cfgAfterRemove, err := config.Read(config.GlobalPath(home))
	if err != nil {
		t.Fatal(err)
	}
	pluginsSec := cfgAfterRemove["plugins"].(map[string]any)
	if _, exists := pluginsSec["demo-plugin"]; exists {
		t.Fatal("expected demo-plugin key removed from config.json")
	}

	// Verify removing a skill belonging to a plugin is rejected cleanly.
	if _, err := reg.Remove("skill", "off-skill", ""); err == nil {
		t.Fatal("expected error when attempting to remove a skill nested inside a plugin")
	}
}

func TestFindWorkspaceRootNeverReturnsHome(t *testing.T) {
	home := t.TempDir()
	if err := os.MkdirAll(filepath.Join(home, ".gemini"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := FindWorkspaceRoot(home, home); got != "" {
		t.Fatalf("expected empty workspace root for home dir, got %q", got)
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
