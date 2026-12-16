// Package lint checks Antigravity skills, rules, and budgets for compliance issues.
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
)

// Issue describes a compliance error or warning on a customization or budget.
type Issue struct {
	Severity string        `json:"severity"`
	Kind     discover.Kind `json:"kind"`
	Name     string        `json:"name"`
	Path     string        `json:"path,omitempty"`
	Message  string        `json:"message"`
}

// Lint evaluates standalone skills, plugin skills, rules, and budget limits.
func Lint(reg *discover.Registry) []Issue {
	if reg == nil {
		return nil
	}
	var issues []Issue

	for _, sk := range reg.Skills {
		issues = append(issues, lintSkill(sk, false)...)
	}
	for _, p := range reg.Plugins {
		for _, sk := range p.Skills {
			issues = append(issues, lintSkill(sk, true)...)
		}
	}
	for _, r := range reg.Rules {
		if r.FrontmatterErr != "" {
			issues = append(issues, Issue{
				Severity: SeverityError,
				Kind:     discover.KindRule,
				Name:     r.Name,
				Path:     r.Path,
				Message:  r.FrontmatterErr,
			})
		}
		if r.SizeBytes > budget.MaxRuleBytes {
			issues = append(issues, Issue{
				Severity: SeverityError,
				Kind:     discover.KindRule,
				Name:     r.Name,
				Path:     r.Path,
				Message:  fmt.Sprintf("rule size %d bytes exceeds %d byte Antigravity cap", r.SizeBytes, budget.MaxRuleBytes),
			})
		}
	}

	sum := budget.Summarize(reg)
	if sum.CustomizationsUsed > sum.CustomizationsLimit {
		issues = append(issues, Issue{
			Severity: SeverityWarning,
			Kind:     discover.KindSkill,
			Name:     "customizations-budget",
			Message:  fmt.Sprintf("active customizations (~%d tokens) exceed %d token budget", sum.CustomizationsUsed, sum.CustomizationsLimit),
		})
	}
	if sum.RulesUsed > sum.RulesLimit {
		issues = append(issues, Issue{
			Severity: SeverityWarning,
			Kind:     discover.KindRule,
			Name:     "rules-budget",
			Message:  fmt.Sprintf("active rules (~%d tokens) exceed %d token budget", sum.RulesUsed, sum.RulesLimit),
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
		if !isPlugin {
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

	if !isPlugin {
		issues = append(issues, checkRelativeLinks(sk)...)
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
