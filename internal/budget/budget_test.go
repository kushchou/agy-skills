package budget

import (
	"testing"

	"github.com/kush-chou/agy-skills/internal/discover"
)

func TestSummarizeSeparatesBudgetsAndCountsManualSkillsZero(t *testing.T) {
	reg := &discover.Registry{
		Skills: []discover.Skill{
			{Name: "auto", Enabled: true, IdleTokens: 40},
			{Name: "manual", Enabled: true, DisableModelInvocation: true, IdleTokens: 0},
			{Name: "off", Enabled: false, IdleTokens: 50},
			{Name: "shadowed", Enabled: false, Overridden: true, IdleTokens: 30},
		},
		Plugins: []discover.Plugin{
			{
				ID:      "p1",
				Enabled: true,
				Skills: []discover.Skill{
					{Name: "ps1", Enabled: true, IdleTokens: 25},
					{Name: "ps2", Enabled: true, DisableModelInvocation: true, IdleTokens: 0},
				},
			},
			{
				ID:      "p2",
				Enabled: false,
				Skills: []discover.Skill{
					{Name: "ps3", Enabled: false, IdleTokens: 80},
				},
			},
		},
		Rules: []discover.Rule{
			{Name: "r1.md", Enabled: true, IdleTokens: 120},
			{Name: "r2.md", Enabled: false, IdleTokens: 500},
		},
		Subagents: []discover.Subagent{
			{Name: "a1", Enabled: true, IdleTokens: 15},
		},
	}

	sum := Summarize(reg)
	if sum.CustomizationsUsed != 80 {
		t.Fatalf("CustomizationsUsed = %d, want 80 (40+25+15)", sum.CustomizationsUsed)
	}
	if sum.RulesUsed != 120 {
		t.Fatalf("RulesUsed = %d, want 120", sum.RulesUsed)
	}
	if sum.SkillsManual != 2 {
		t.Fatalf("SkillsManual = %d, want 2", sum.SkillsManual)
	}
	if sum.SkillsActive != 2 || sum.SkillsDisabled != 2 {
		t.Fatalf("unexpected skill counts: active=%d disabled=%d", sum.SkillsActive, sum.SkillsDisabled)
	}
	if sum.PluginsActive != 1 || sum.PluginsDisabled != 1 || sum.PluginSkills != 2 {
		t.Fatalf("unexpected plugin counts: %+v", sum)
	}
}
