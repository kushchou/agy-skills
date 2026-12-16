// Package budget computes separate Antigravity token budgets for customizations and rules.
package budget

import "github.com/kush-chou/agy-skills/internal/discover"

// Hard Antigravity platform limits.
const (
	DefaultCustomizationsBudget = 20000
	DefaultRulesBudget          = 20000
	MaxRuleBytes                = 24000
	MaxSkillReadLines           = 800
	MaxSkillReadBytes           = 46080 // 45 KiB
)

// Summary captures token usage and active/disabled counts across both Antigravity budgets.
type Summary struct {
	CustomizationsUsed  int `json:"customizations_used"`
	CustomizationsLimit int `json:"customizations_limit"`
	SkillsTokens        int `json:"skills_tokens"`
	PluginSkillsTokens  int `json:"plugin_skills_tokens"`
	SubagentsTokens     int `json:"subagents_tokens"`

	RulesUsed  int `json:"rules_used"`
	RulesLimit int `json:"rules_limit"`

	SkillsActive   int `json:"skills_active"`
	SkillsDisabled int `json:"skills_disabled"`
	SkillsManual   int `json:"skills_manual"`

	RulesActive   int `json:"rules_active"`
	RulesDisabled int `json:"rules_disabled"`

	PluginsActive   int `json:"plugins_active"`
	PluginsDisabled int `json:"plugins_disabled"`
	PluginSkills    int `json:"plugin_skills_active"`

	SubagentsActive   int `json:"subagents_active"`
	SubagentsDisabled int `json:"subagents_disabled"`
}

// EstimateTokens approximates token count (~4 chars per token).
func EstimateTokens(text string) int {
	return discover.EstimateTokens(text)
}

// Summarize aggregates separate customization and rule budgets from a Registry.
func Summarize(reg *discover.Registry) Summary {
	s := Summary{
		CustomizationsLimit: DefaultCustomizationsBudget,
		RulesLimit:          DefaultRulesBudget,
	}
	if reg == nil {
		return s
	}

	for _, sk := range reg.Skills {
		if sk.DisableModelInvocation {
			s.SkillsManual++
		}
		if sk.Enabled && !sk.Overridden {
			s.SkillsActive++
			s.SkillsTokens += sk.IdleTokens
		} else {
			s.SkillsDisabled++
		}
	}

	for _, p := range reg.Plugins {
		if p.Enabled {
			s.PluginsActive++
		} else {
			s.PluginsDisabled++
		}
		for _, sk := range p.Skills {
			if sk.DisableModelInvocation {
				s.SkillsManual++
			}
			if sk.Enabled {
				s.PluginSkills++
				s.PluginSkillsTokens += sk.IdleTokens
			}
		}
	}

	for _, a := range reg.Subagents {
		if a.Enabled && !a.Overridden {
			s.SubagentsActive++
			s.SubagentsTokens += a.IdleTokens
		} else {
			s.SubagentsDisabled++
		}
	}

	for _, r := range reg.Rules {
		if r.Enabled && !r.Overridden {
			s.RulesActive++
			s.RulesUsed += r.IdleTokens
		} else {
			s.RulesDisabled++
		}
	}

	s.CustomizationsUsed = s.SkillsTokens + s.PluginSkillsTokens + s.SubagentsTokens
	return s
}
