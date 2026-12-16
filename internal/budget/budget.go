// Package budget computes separate Antigravity token budgets for customizations and rules.
package budget

import (
	"sort"

	"github.com/kush-chou/agy-skills/internal/discover"
)

// Official Antigravity platform limits and Agent Skills standard recommendations.
const (
	DefaultCustomizationsBudget = 20000
	DefaultRulesBudget          = 20000
	MaxRuleBytes                = 24000
	MaxSkillPreloadBodyBytes    = 24000
	MaxSkillReadLines           = 800
	MaxSkillReadBytes           = 46080 // 45 KiB

	RecommendedSkillNameChars = 64
	RecommendedSkillDescChars = 1024
	RecommendedSkillBodyLines = 500
)

// Contributor represents a single item consuming tokens in a budget, ordered largest-first
// to identify eviction or demotion candidates.
type Contributor struct {
	Kind   discover.Kind `json:"kind"`
	Name   string        `json:"name"`
	Source string        `json:"source,omitempty"`
	Tokens int           `json:"tokens"`
}

// Summary captures token usage, counts, and top eviction candidates across both budgets.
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

	TopCustomizations []Contributor `json:"top_customizations,omitempty"`
	TopRules          []Contributor `json:"top_rules,omitempty"`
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

	var customContribs []Contributor
	var ruleContribs []Contributor

	for _, sk := range reg.Skills {
		if sk.DisableModelInvocation {
			s.SkillsManual++
		}
		if sk.Enabled && !sk.Overridden {
			s.SkillsActive++
			s.SkillsTokens += sk.IdleTokens
			if sk.IdleTokens > 0 {
				customContribs = append(customContribs, Contributor{
					Kind:   discover.KindSkill,
					Name:   sk.Name,
					Source: string(sk.Scope),
					Tokens: sk.IdleTokens,
				})
			}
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
				if sk.IdleTokens > 0 {
					customContribs = append(customContribs, Contributor{
						Kind:   discover.KindSkill,
						Name:   p.ID + ":" + sk.Name,
						Source: "plugin:" + p.ID,
						Tokens: sk.IdleTokens,
					})
				}
			}
		}
		for _, r := range p.Rules {
			if r.Enabled {
				s.RulesActive++
				s.RulesUsed += r.IdleTokens
				if r.IdleTokens > 0 {
					ruleContribs = append(ruleContribs, Contributor{
						Kind:   discover.KindRule,
						Name:   p.ID + "/" + r.Name,
						Source: "plugin:" + p.ID,
						Tokens: r.IdleTokens,
					})
				}
			} else {
				s.RulesDisabled++
			}
		}
		for _, a := range p.Subagents {
			if a.Enabled {
				s.SubagentsActive++
				s.SubagentsTokens += a.IdleTokens
				if a.IdleTokens > 0 {
					customContribs = append(customContribs, Contributor{
						Kind:   discover.KindSubagent,
						Name:   p.ID + ":" + a.Name,
						Source: "plugin:" + p.ID,
						Tokens: a.IdleTokens,
					})
				}
			} else {
				s.SubagentsDisabled++
			}
		}
	}

	for _, a := range reg.Subagents {
		if a.Enabled && !a.Overridden {
			s.SubagentsActive++
			s.SubagentsTokens += a.IdleTokens
			if a.IdleTokens > 0 {
				customContribs = append(customContribs, Contributor{
					Kind:   discover.KindSubagent,
					Name:   a.Name,
					Source: string(a.Scope),
					Tokens: a.IdleTokens,
				})
			}
		} else {
			s.SubagentsDisabled++
		}
	}

	for _, r := range reg.Rules {
		if r.Enabled {
			s.RulesActive++
			s.RulesUsed += r.IdleTokens
			if r.IdleTokens > 0 {
				ruleContribs = append(ruleContribs, Contributor{
					Kind:   discover.KindRule,
					Name:   r.Name,
					Source: string(r.Scope),
					Tokens: r.IdleTokens,
				})
			}
		} else {
			s.RulesDisabled++
		}
	}

	s.CustomizationsUsed = s.SkillsTokens + s.PluginSkillsTokens + s.SubagentsTokens
	s.TopCustomizations = topN(customContribs, 10)
	s.TopRules = topN(ruleContribs, 10)
	return s
}

func topN(items []Contributor, limit int) []Contributor {
	if len(items) == 0 {
		return nil
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Tokens != items[j].Tokens {
			return items[i].Tokens > items[j].Tokens
		}
		return items[i].Name < items[j].Name
	})
	if len(items) > limit {
		items = items[:limit]
	}
	return items
}
