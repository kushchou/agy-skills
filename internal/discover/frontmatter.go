package discover

import (
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

// Frontmatter stores parsed YAML metadata from a markdown file header.
type Frontmatter struct {
	Name                   string `yaml:"name"`
	Description            string `yaml:"description"`
	Trigger                string `yaml:"trigger"`
	DisableModelInvocation bool   `yaml:"disable-model-invocation"`
}

// ParseFrontmatter extracts a leading YAML frontmatter block and returns metadata,
// remaining markdown body, and whether frontmatter was present.
func ParseFrontmatter(content string) (Frontmatter, string, bool, error) {
	normalized := strings.ReplaceAll(content, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "---" {
		return Frontmatter{}, normalized, false, nil
	}

	endIdx := -1
	for i := 1; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "---" {
			endIdx = i
			break
		}
	}
	if endIdx == -1 {
		return Frontmatter{}, normalized, true, fmt.Errorf("unterminated YAML frontmatter")
	}

	yamlText := strings.Join(lines[1:endIdx], "\n")
	var fm Frontmatter
	if err := yaml.Unmarshal([]byte(yamlText), &fm); err != nil {
		return Frontmatter{}, strings.Join(lines[endIdx+1:], "\n"), true, fmt.Errorf("invalid YAML frontmatter: %w", err)
	}

	fm.Name = strings.TrimSpace(fm.Name)
	fm.Description = strings.TrimSpace(fm.Description)
	fm.Trigger = strings.TrimSpace(fm.Trigger)
	body := strings.Join(lines[endIdx+1:], "\n")
	return fm, body, true, nil
}
