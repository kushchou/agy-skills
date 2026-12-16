package budget

import (
	"testing"

	"github.com/kush-chou/agy-skills/internal/discover"
)

func TestSummarizeSeparatesBudgetsAndRanksEvictionCandidates(t *testing.T) {
	reg := &discover.Registry{
		Skills: []discover.Skill{
			{Name: "auto", Scope: discover.ScopeGlobal, Enabled: true, IdleTokens: 40},
			{Name: "manual", Scope: discover.ScopeGlobal, Enabled: true, DisableModelInvocation: true, IdleTokens: 0},
			{Name: "off", Scope: discover.ScopeGlobal, Enabled: false, IdleTokens: 50},
			{Name: "shadowed", Scope: discover.ScopeGlobal, Enabled: false, Overridden: true, IdleTokens: 30},
		},
		Plugins: []discover.Plugin{
			{
				ID:      "p1",
				Enabled: true,
				Skills: []discover.Skill{
					{Name: "ps1", Enabled: true, IdleTokens: 90},
					{Name: "ps2", Enabled: true, DisableModelInvocation: true, IdleTokens: 0},
				},
				Rules: []discover.Rule{
					{Name: "AGENTS.md", Enabled: true, IdleTokens: 60},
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
			{Name: "r1.md", Scope: discover.ScopeGlobal, Enabled: true, IdleTokens: 120},
			{Name: "r2.md", Scope: discover.ScopeGlobal, Enabled: false, IdleTokens: 500},
		},
		Subagents: []discover.Subagent{
			{Name: "a1", Scope: discover.ScopeWorkspace, Enabled: true, IdleTokens: 15},
		},
	}

	sum := Summarize(reg)
	if sum.CustomizationsUsed != 145 {
		t.Fatalf("CustomizationsUsed = %d, want 145 (40+90+15)", sum.CustomizationsUsed)
	}
	if sum.RulesUsed != 180 {
		t.Fatalf("RulesUsed = %d, want 180 (120+60)", sum.RulesUsed)
	}
	if sum.SkillsManual != 2 {
		t.Fatalf("SkillsManual = %d, want 2", sum.SkillsManual)
	}
	if len(sum.TopCustomizations) == 0 || sum.TopCustomizations[0].Name != "p1:ps1" {
		t.Fatalf("expected p1:ps1 as top eviction candidate, got %+v", sum.TopCustomizations)
	}
	if len(sum.TopRules) == 0 || sum.TopRules[0].Name != "r1.md" {
		t.Fatalf("expected r1.md as top demotion candidate, got %+v", sum.TopRules)
	}
}
