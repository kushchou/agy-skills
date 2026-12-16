package lint

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kush-chou/agy-skills/internal/budget"
	"github.com/kush-chou/agy-skills/internal/discover"
)

func TestLintRulesAndSkillConstraints(t *testing.T) {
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
				Enabled:     true,
			},
		},
		Plugins: []discover.Plugin{
			{
				ID:      "android-cli-plugin",
				Enabled: true,
				Skills: []discover.Skill{
					{
						Name:        "android-device-hub",
						DirName:     "device-hub",
						Description: "Valid plugin skill despite dir mismatch",
						Plugin:      "android-cli-plugin",
						File:        filepath.Join(dir, "device-hub", "SKILL.md"),
						Enabled:     true,
					},
				},
			},
		},
		Rules: []discover.Rule{
			{
				Name:      "oversized.md",
				SizeBytes: budget.MaxRuleBytes + 1,
				Enabled:   true,
			},
		},
	}

	issues := Lint(reg)

	var sawDirMismatch, sawBrokenLink, sawOversizedRule, sawPluginDirFalsePos bool
	for _, iss := range issues {
		if iss.Name == "my-skill" && iss.Severity == SeverityError && strings.Contains(iss.Message, "does not match") {
			sawDirMismatch = true
		}
		if iss.Name == "my-skill" && iss.Severity == SeverityWarning && strings.Contains(iss.Message, "missing.md") {
			sawBrokenLink = true
		}
		if iss.Name == "my-skill" && strings.Contains(iss.Message, "nope.md") {
			t.Fatalf("did not expect inline code link to be flagged: %+v", iss)
		}
		if iss.Name == "oversized.md" && iss.Severity == SeverityError {
			sawOversizedRule = true
		}
		if iss.Name == "android-device-hub" {
			sawPluginDirFalsePos = true
		}
	}

	if !sawDirMismatch || !sawBrokenLink || !sawOversizedRule {
		t.Fatalf("missing expected lint issues: dirMismatch=%v brokenLink=%v oversized=%v; got=%+v", sawDirMismatch, sawBrokenLink, sawOversizedRule, issues)
	}
	if sawPluginDirFalsePos {
		t.Fatalf("plugin skill should not trigger dir-mismatch error: %+v", issues)
	}
}
