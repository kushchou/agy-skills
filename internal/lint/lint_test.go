package lint

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kush-chou/agy-skills/internal/budget"
	"github.com/kush-chou/agy-skills/internal/discover"
)

func TestLintOfficialAntigravityRules(t *testing.T) {
	dir := t.TempDir()
	skillDir := filepath.Join(dir, "bad_dir")
	if err := os.MkdirAll(skillDir, 0o755); err != nil {
		t.Fatal(err)
	}
	skillFile := filepath.Join(skillDir, "SKILL.md")
	content := "---\nname: my-skill\ndescription: Test skill\n---\n\nSee [broken](./missing.md) and `[ignored](./nope.md)`.\n"
	if err := os.WriteFile(skillFile, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	reg := &discover.Registry{
		Skills: []discover.Skill{
			{
				Name:        "my-skill",
				DirName:     "bad_dir",
				Description: "Test skill",
				Path:        skillDir,
				File:        skillFile,
				Lines:       6,
				SizeBytes:   int64(len(content)),
				BodyBytes:   int64(len(content)),
				Enabled:     true,
			},
			{
				Name:        "long-desc",
				DirName:     "long-desc",
				Description: strings.Repeat("x", budget.RecommendedSkillDescChars+5),
				Path:        filepath.Join(dir, "long-desc"),
				File:        filepath.Join(dir, "long-desc", "SKILL.md"),
				BodyBytes:   budget.MaxSkillPreloadBodyBytes + 10,
				Enabled:     true,
			},
		},
		Plugins: []discover.Plugin{
			{
				ID:           "p1",
				ManifestName: "same-name",
				Enabled:      true,
				Skills: []discover.Skill{
					{
						Name:        "android-device-hub",
						DirName:     "device-hub",
						Description: "Valid plugin skill despite dir mismatch",
						Plugin:      "p1",
						File:        filepath.Join(dir, "device-hub", "SKILL.md"),
						BodyBytes:   budget.MaxSkillPreloadBodyBytes + 50,
						Enabled:     true,
					},
				},
			},
			{
				ID:           "p2",
				ManifestName: "same-name",
				Enabled:      true,
			},
		},
		Rules: []discover.Rule{
			{
				Name:          "oversized.md",
				IsModular:     true,
				Trigger:       "always_on",
				ExpandedBytes: budget.MaxRuleBytes + 1,
				Enabled:       true,
			},
			{
				Name:      "bad-trigger.md",
				IsModular: true,
				Trigger:   "alwaysOn",
				Enabled:   true,
			},
			{
				Name:      "missing-glob.md",
				IsModular: true,
				Trigger:   "glob",
				Enabled:   true,
			},
		},
	}

	issues := Lint(reg)

	var (
		sawDirMismatch, sawBrokenLink, sawOversizedRule bool
		sawBadTrigger, sawMissingGlob, sawCollision     bool
		sawLongDesc, sawPreloadLimit, sawPluginDirFP    bool
	)
	for _, iss := range issues {
		switch {
		case iss.Name == "my-skill" && iss.Severity == SeverityError && strings.Contains(iss.Message, "does not match"):
			sawDirMismatch = true
		case iss.Name == "my-skill" && iss.Severity == SeverityWarning && strings.Contains(iss.Message, "missing.md"):
			sawBrokenLink = true
		case iss.Name == "my-skill" && strings.Contains(iss.Message, "nope.md"):
			t.Fatalf("did not expect inline code link to be flagged: %+v", iss)
		case iss.Name == "oversized.md" && iss.Severity == SeverityError:
			sawOversizedRule = true
		case iss.Name == "bad-trigger.md" && iss.Severity == SeverityError && strings.Contains(iss.Message, "alwaysOn"):
			sawBadTrigger = true
		case iss.Name == "missing-glob.md" && iss.Severity == SeverityError && strings.Contains(iss.Message, "globs"):
			sawMissingGlob = true
		case iss.Name == "p2" && iss.Kind == discover.KindPlugin && strings.Contains(iss.Message, "collides"):
			sawCollision = true
		case iss.Name == "long-desc" && strings.Contains(iss.Message, "1024"):
			sawLongDesc = true
		case iss.Name == "long-desc" && strings.Contains(iss.Message, "24000"):
			sawPreloadLimit = true
		case iss.Name == "android-device-hub":
			sawPluginDirFP = true
		}
	}

	if !sawDirMismatch || !sawBrokenLink || !sawOversizedRule || !sawBadTrigger || !sawMissingGlob || !sawCollision || !sawLongDesc || !sawPreloadLimit {
		t.Fatalf("missing expected issues: dir=%v link=%v over=%v trig=%v glob=%v col=%v desc=%v preload=%v; got=%+v",
			sawDirMismatch, sawBrokenLink, sawOversizedRule, sawBadTrigger, sawMissingGlob, sawCollision, sawLongDesc, sawPreloadLimit, issues)
	}
	if sawPluginDirFP {
		t.Fatalf("default Lint(reg) should skip plugin-internal skill warnings: %+v", issues)
	}

	optIssues := LintWithOptions(reg, Options{IncludePluginComponents: true})
	var sawPluginBodyWarn, sawPluginDirErr bool
	for _, iss := range optIssues {
		if iss.Name == "android-device-hub" && strings.Contains(iss.Message, "24000") {
			sawPluginBodyWarn = true
		}
		if iss.Name == "android-device-hub" && strings.Contains(iss.Message, "does not match") {
			sawPluginDirErr = true
		}
	}
	if !sawPluginBodyWarn || sawPluginDirErr {
		t.Fatalf("IncludePluginComponents=true should warn on body size without dir mismatch error: %+v", optIssues)
	}
}
