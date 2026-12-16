// Package lint checks Antigravity skills, rules, plugins, and budgets for compliance issues.
package lint

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/kush-chou/agy-skills/internal/budget"
	"github.com/kush-chou/agy-skills/internal/discover"
)

// Severity levels for lint issues.
const (
	SeverityError   = "error"
	SeverityWarning = "warning"
)

var (
	hyphenatedNameRe = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	fencedCodeRe     = regexp.MustCompile("(?s)```.*?```")
	inlineCodeRe     = regexp.MustCompile("`[^`\n]+`")
	markdownLinkRe   = regexp.MustCompile(`\[[^\]]*\]\(([^)\s]+)\)`)
	validTriggers    = map[string]bool{
		"always_on":      true,
		"model_decision": true,
		"glob":           true,
		"manual":         true,
	}
)

// Options controls which scopes are checked by LintWithOptions.
type Options struct {
	IncludePluginComponents bool
}

// Issue describes a compliance error or warning on a customization or budget.
type Issue struct {
	Severity string        `json:"severity"`
	Kind     discover.Kind `json:"kind"`
	Name     string        `json:"name"`
	Path     string        `json:"path,omitempty"`
	Message  string        `json:"message"`
}

// Lint evaluates standalone skills, standalone/modular rules, plugin manifests, and budget limits.
func Lint(reg *discover.Registry) []Issue {
	return LintWithOptions(reg, Options{})
}

// LintWithOptions evaluates customizations, optionally including bundled plugin skills and rules.
func LintWithOptions(reg *discover.Registry, opts Options) []Issue {
	if reg == nil {
		return nil
	}
	var issues []Issue

	for _, sk := range reg.Skills {
		issues = append(issues, lintSkill(sk, false)...)
	}

	pluginNames := map[string]string{}
	for _, p := range reg.Plugins {
		if p.ManifestErr != "" {
			issues = append(issues, Issue{
				Severity: SeverityError,
				Kind:     discover.KindPlugin,
				Name:     p.ID,
				Path:     p.Path,
				Message:  p.ManifestErr,
			})
		}
		if p.ManifestName != "" {
			if prev, exists := pluginNames[p.ManifestName]; exists {
				issues = append(issues, Issue{
					Severity: SeverityError,
					Kind:     discover.KindPlugin,
					Name:     p.ID,
					Path:     p.Path,
					Message:  fmt.Sprintf("plugin manifest name %q collides with %q (Antigravity silently drops one)", p.ManifestName, prev),
				})
			} else {
				pluginNames[p.ManifestName] = p.ID
			}
		}
		if opts.IncludePluginComponents {
			for _, sk := range p.Skills {
				issues = append(issues, lintSkill(sk, true)...)
			}
			for _, r := range p.Rules {
				issues = append(issues, lintRule(r)...)
			}
		}
	}

	for _, r := range reg.Rules {
		issues = append(issues, lintRule(r)...)
	}

	sum := budget.Summarize(reg)
	if sum.CustomizationsUsed > sum.CustomizationsLimit {
		topHint := ""
		if len(sum.TopCustomizations) > 0 {
			top := sum.TopCustomizations[0]
			topHint = fmt.Sprintf("; largest eviction candidate: %s (~%d tok)", top.Name, top.Tokens)
		}
		issues = append(issues, Issue{
			Severity: SeverityWarning,
			Kind:     discover.KindSkill,
			Name:     "customizations-budget",
			Message:  fmt.Sprintf("active customizations (~%d tokens) exceed %d token budget%s", sum.CustomizationsUsed, sum.CustomizationsLimit, topHint),
		})
	}
	if sum.RulesUsed > sum.RulesLimit {
		topHint := ""
		if len(sum.TopRules) > 0 {
			top := sum.TopRules[0]
			topHint = fmt.Sprintf("; largest demotion candidate: %s (~%d tok)", top.Name, top.Tokens)
		}
		issues = append(issues, Issue{
			Severity: SeverityWarning,
			Kind:     discover.KindRule,
			Name:     "rules-budget",
			Message:  fmt.Sprintf("active rules (~%d tokens) exceed %d token budget%s", sum.RulesUsed, sum.RulesLimit, topHint),
		})
	}

	return issues
}

func lintSkill(sk discover.Skill, isPlugin bool) []Issue {
	var issues []Issue

	if sk.FrontmatterErr != "" {
		issues = append(issues, Issue{
			Severity: SeverityError,
			Kind:     discover.KindSkill,
			Name:     sk.Name,
			Path:     sk.File,
			Message:  sk.FrontmatterErr,
		})
	} else {
		if strings.TrimSpace(sk.Description) == "" {
			issues = append(issues, Issue{
				Severity: SeverityError,
				Kind:     discover.KindSkill,
				Name:     sk.Name,
				Path:     sk.File,
				Message:  "missing required frontmatter field: description",
			})
		}
		if !isPlugin && !sk.Versioned {
			if !hyphenatedNameRe.MatchString(sk.Name) {
				issues = append(issues, Issue{
					Severity: SeverityError,
					Kind:     discover.KindSkill,
					Name:     sk.Name,
					Path:     sk.File,
					Message:  fmt.Sprintf("skill name %q must be lowercase hyphenated (^[a-z0-9]+(-[a-z0-9]+)*$)", sk.Name),
				})
			}
			if sk.Name != sk.DirName {
				issues = append(issues, Issue{
					Severity: SeverityError,
					Kind:     discover.KindSkill,
					Name:     sk.Name,
					Path:     sk.File,
					Message:  fmt.Sprintf("directory name %q does not match skill name %q", sk.DirName, sk.Name),
				})
			}
		}
		if len(sk.Name) > budget.RecommendedSkillNameChars {
			issues = append(issues, Issue{
				Severity: SeverityWarning,
				Kind:     discover.KindSkill,
				Name:     sk.Name,
				Path:     sk.File,
				Message:  fmt.Sprintf("skill name length %d exceeds recommended %d chars", len(sk.Name), budget.RecommendedSkillNameChars),
			})
		}
		if len(sk.Description) > budget.RecommendedSkillDescChars {
			issues = append(issues, Issue{
				Severity: SeverityWarning,
				Kind:     discover.KindSkill,
				Name:     sk.Name,
				Path:     sk.File,
				Message:  fmt.Sprintf("description length %d exceeds recommended %d chars", len(sk.Description), budget.RecommendedSkillDescChars),
			})
		}
	}

	if sk.Lines > budget.MaxSkillReadLines || sk.SizeBytes > budget.MaxSkillReadBytes {
		issues = append(issues, Issue{
			Severity: SeverityWarning,
			Kind:     discover.KindSkill,
			Name:     sk.Name,
			Path:     sk.File,
			Message:  fmt.Sprintf("exceeds single read_file ceiling (%d lines, %d bytes; limit %d lines / %d bytes)", sk.Lines, sk.SizeBytes, budget.MaxSkillReadLines, budget.MaxSkillReadBytes),
		})
	}
	if sk.BodyBytes > budget.MaxSkillPreloadBodyBytes {
		issues = append(issues, Issue{
			Severity: SeverityWarning,
			Kind:     discover.KindSkill,
			Name:     sk.Name,
			Path:     sk.File,
			Message:  fmt.Sprintf("markdown body %d bytes exceeds %d byte preloaded body limit", sk.BodyBytes, budget.MaxSkillPreloadBodyBytes),
		})
	}

	if !isPlugin {
		issues = append(issues, checkRelativeLinks(sk)...)
	}
	return issues
}

func lintRule(r discover.Rule) []Issue {
	var issues []Issue

	if r.FrontmatterErr != "" {
		issues = append(issues, Issue{
			Severity: SeverityError,
			Kind:     discover.KindRule,
			Name:     r.Name,
			Path:     r.Path,
			Message:  r.FrontmatterErr,
		})
	} else if r.IsModular {
		if r.Trigger == "" {
			issues = append(issues, Issue{
				Severity: SeverityError,
				Kind:     discover.KindRule,
				Name:     r.Name,
				Path:     r.Path,
				Message:  "missing required frontmatter trigger (always_on | model_decision | glob | manual); silently discarded by Antigravity",
			})
		} else if !validTriggers[r.Trigger] {
			issues = append(issues, Issue{
				Severity: SeverityError,
				Kind:     discover.KindRule,
				Name:     r.Name,
				Path:     r.Path,
				Message:  fmt.Sprintf("invalid trigger %q (must be always_on, model_decision, glob, or manual); silently discarded by Antigravity", r.Trigger),
			})
		}
		if r.Trigger == "model_decision" && strings.TrimSpace(r.Description) == "" {
			issues = append(issues, Issue{
				Severity: SeverityError,
				Kind:     discover.KindRule,
				Name:     r.Name,
				Path:     r.Path,
				Message:  "model_decision trigger requires frontmatter description",
			})
		}
		if r.Trigger == "glob" && strings.TrimSpace(r.Globs) == "" {
			issues = append(issues, Issue{
				Severity: SeverityError,
				Kind:     discover.KindRule,
				Name:     r.Name,
				Path:     r.Path,
				Message:  "glob trigger requires frontmatter globs (or glob)",
			})
		}
	}

	if r.IncludeErr != "" {
		issues = append(issues, Issue{
			Severity: SeverityWarning,
			Kind:     discover.KindRule,
			Name:     r.Name,
			Path:     r.Path,
			Message:  r.IncludeErr,
		})
	}

	effectiveBytes := r.ExpandedBytes
	if effectiveBytes == 0 {
		effectiveBytes = r.SizeBytes
	}
	if effectiveBytes > budget.MaxRuleBytes {
		issues = append(issues, Issue{
			Severity: SeverityError,
			Kind:     discover.KindRule,
			Name:     r.Name,
			Path:     r.Path,
			Message:  fmt.Sprintf("expanded rule size %d bytes exceeds %d byte Antigravity cap", effectiveBytes, budget.MaxRuleBytes),
		})
	}
	return issues
}

func checkRelativeLinks(sk discover.Skill) []Issue {
	raw, err := os.ReadFile(sk.File)
	if err != nil {
		return nil
	}
	stripped := fencedCodeRe.ReplaceAllString(string(raw), "")
	stripped = inlineCodeRe.ReplaceAllString(stripped, "")

	var issues []Issue
	seen := map[string]bool{}
	baseDir := filepath.Dir(sk.File)

	for _, m := range markdownLinkRe.FindAllStringSubmatch(stripped, -1) {
		target := strings.TrimSpace(m[1])
		if target == "" || seen[target] {
			continue
		}
		if strings.HasPrefix(target, "#") ||
			strings.HasPrefix(target, "http://") ||
			strings.HasPrefix(target, "https://") ||
			strings.HasPrefix(target, "mailto:") ||
			strings.HasPrefix(target, "file://") ||
			strings.ContainsAny(target, "<>") {
			continue
		}
		cleanRel := target
		if idx := strings.IndexAny(cleanRel, "#?"); idx != -1 {
			cleanRel = cleanRel[:idx]
		}
		if cleanRel == "" {
			continue
		}
		seen[target] = true

		resolved := filepath.Join(baseDir, filepath.FromSlash(cleanRel))
		if _, err := os.Stat(resolved); err != nil {
			issues = append(issues, Issue{
				Severity: SeverityWarning,
				Kind:     discover.KindSkill,
				Name:     sk.Name,
				Path:     sk.File,
				Message:  fmt.Sprintf("broken relative link: %s", target),
			})
		}
	}
	return issues
}
