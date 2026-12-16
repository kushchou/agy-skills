package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/kush-chou/agy-skills/internal/config"
	"github.com/kush-chou/agy-skills/internal/discover"
)

func TestModelNavigationFilterToggleAndRemoval(t *testing.T) {
	home := t.TempDir()
	ws := t.TempDir()
	if err := os.MkdirAll(filepath.Join(ws, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}

	writeTestFile(t, filepath.Join(home, ".gemini", "config", "skills", "alpha-skill", "SKILL.md"), `---
name: alpha-skill
description: Alpha auto skill.
---

# Alpha
`)
	writeTestFile(t, filepath.Join(home, ".gemini", "config", "skills", "beta-manual", "SKILL.md"), `---
name: beta-manual
description: Beta manual skill.
disable-model-invocation: true
---

# Beta
`)
	writeTestFile(t, filepath.Join(ws, ".agents", "rules", "ws-rule.md"), `---
trigger: always_on
description: Workspace rule.
---

Keep things simple.
`)

	reg, err := discover.Discover(ws, home)
	if err != nil {
		t.Fatalf("Discover failed: %v", err)
	}

	m := NewModel(reg)

	// 1. Resize wide & narrow without panic.
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	wideView := m.View()
	if !strings.Contains(wideView, "alpha-skill") || !strings.Contains(wideView, "Customizations") {
		t.Fatalf("unexpected wide view:\n%s", wideView)
	}

	m.Update(tea.WindowSizeMsg{Width: 72, Height: 24})
	narrowView := m.View()
	if !strings.Contains(narrowView, "alpha-skill") {
		t.Fatalf("unexpected narrow view:\n%s", narrowView)
	}
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})

	// 2. Tab switching & scope cycling.
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'4'}}) // Rules tab
	if m.activeTab != tabRules || len(m.filtered) != 1 || m.filtered[0].name != "ws-rule.md" {
		t.Fatalf("expected Rules tab with ws-rule.md, got tab=%d items=%+v", m.activeTab, m.filtered)
	}

	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'2'}}) // Skills tab
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}}) // scope -> workspace
	if len(m.filtered) != 0 {
		t.Fatalf("expected 0 workspace skills, got %d", len(m.filtered))
	}
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}}) // scope -> global
	if len(m.filtered) != 2 {
		t.Fatalf("expected 2 global skills, got %d", len(m.filtered))
	}

	// 3. Filter with '/' for "alpha" and confirm with Enter.
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	for _, r := range "alpha" {
		m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if len(m.filtered) != 1 || m.filtered[0].name != "alpha-skill" {
		t.Fatalf("expected filtered alpha-skill, got %+v", m.filtered)
	}

	// 4. Space toggles alpha-skill off in config.json without creating .disabled/.
	m.Update(tea.KeyMsg{Type: tea.KeySpace})
	cfg, err := config.Read(config.GlobalPath(home))
	if err != nil {
		t.Fatal(err)
	}
	if config.IsEnabled(cfg, config.SectionSkills, "alpha-skill") {
		t.Fatal("expected alpha-skill disabled in config.json")
	}
	if _, err := os.Stat(filepath.Join(home, ".gemini", "config", "skills", ".disabled")); !os.IsNotExist(err) {
		t.Fatal("TUI toggle must never create .disabled")
	}

	// 5. 'd' -> 'n' cancels; 'd' -> 'y' deletes alpha-skill.
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	if !m.confirmRemove {
		t.Fatal("expected confirmRemove=true after pressing d")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'n'}})
	if m.confirmRemove {
		t.Fatal("expected confirmRemove=false after pressing n")
	}
	if _, err := os.Stat(filepath.Join(home, ".gemini", "config", "skills", "alpha-skill")); err != nil {
		t.Fatalf("expected alpha-skill to remain after cancelling: %v", err)
	}

	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'y'}})
	if _, err := os.Stat(filepath.Join(home, ".gemini", "config", "skills", "alpha-skill")); !os.IsNotExist(err) {
		t.Fatal("expected alpha-skill directory deleted after confirming y")
	}
}

func TestViewNeverOverflowsTerminalBounds(t *testing.T) {
	home := t.TempDir()
	ws := t.TempDir()
	if err := os.MkdirAll(filepath.Join(ws, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}

	writeTestFile(t, filepath.Join(home, ".gemini", "config", "plugins", "android-cli-plugin", "plugin.json"), `{"name": "android-cli-plugin"}`)
	writeTestFile(t, filepath.Join(home, ".gemini", "config", "plugins", "android-cli-plugin", "skills", "android-device-hub", "SKILL.md"), `---
name: android-device-hub
description: Very long description that should wrap cleanly inside the right detail pane without ever overflowing the terminal width or height bounds.
---

# Device Hub
`)
	writeTestFile(t, filepath.Join(home, ".gemini", "config", "skills", "navigation-event", "SKILL.md"), `---
name: navigation-event
description: Navigation event skill.
---

# Nav
`)

	reg, err := discover.Discover(ws, home)
	if err != nil {
		t.Fatalf("Discover failed: %v", err)
	}

	sizes := []struct{ w, h int }{
		{120, 36},
		{100, 30},
		{90, 26},
		{84, 24},
		{72, 22},
		{60, 20},
	}

	for _, sz := range sizes {
		m := NewModel(reg)
		m.Update(tea.WindowSizeMsg{Width: sz.w, Height: sz.h})

		for _, mode := range []string{"normal", "filter", "confirm"} {
			switch mode {
			case "filter":
				m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
			case "confirm":
				m.Update(tea.KeyMsg{Type: tea.KeyEsc})
				m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
			}

			view := m.View()
			if strings.Contains(view, "\ntok") {
				t.Fatalf("size %dx%d (%s) wrapped 'tok' onto a second line:\n%s", sz.w, sz.h, mode, view)
			}
			lines := strings.Split(view, "\n")
			if len(lines) > sz.h {
				t.Fatalf("size %dx%d (%s) exceeded height: got %d lines\n%s", sz.w, sz.h, mode, len(lines), view)
			}
			for i, line := range lines {
				if lw := lipgloss.Width(line); lw > sz.w {
					t.Fatalf("size %dx%d (%s) line %d width %d > %d: %q", sz.w, sz.h, mode, i, lw, sz.w, line)
				}
			}
		}
	}
}

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
