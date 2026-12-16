package tui

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/kush-chou/agy-skills/internal/discover"
	"github.com/kush-chou/agy-skills/internal/lint"
)

func (m *Model) View() string {
	width := m.width
	if width < 40 {
		width = 40
	}

	var sections []string
	sections = append(sections, m.renderHeader(width))
	sections = append(sections, m.renderTabs(width))

	if m.confirmRemove && m.removeTarget != nil {
		msg := fmt.Sprintf("Remove %s %q from disk and config?  [y] Yes, delete   [n/Esc] Cancel", m.removeTarget.kind, m.removeTarget.name)
		sections = append(sections, confirmBannerStyle.Width(maxInt(20, width-2)).Render(msg))
	} else if m.filtering || m.filterInput.Value() != "" {
		prefix := keyHintStyle.Render("Filter (/): ")
		suffix := mutedStyle.Render("  (Enter keep · Esc clear)")
		if !m.filtering {
			suffix = mutedStyle.Render("  (/ edit · Esc clear)")
		}
		sections = append(sections, prefix+m.filterInput.View()+suffix)
	}

	sections = append(sections, m.renderMainPanes(width))
	sections = append(sections, m.renderFooter(width))

	return strings.Join(sections, "\n")
}

func (m *Model) renderHeader(width int) string {
	wsLabel := "global only"
	if m.reg != nil && m.reg.WorkspaceRoot != "" {
		wsLabel = filepath.Base(m.reg.WorkspaceRoot)
	}

	errCount, warnCount := 0, 0
	for _, iss := range m.issues {
		if iss.Severity == lint.SeverityError {
			errCount++
		} else {
			warnCount++
		}
	}

	lintBadge := activeIconStyle.Render("✔ lint clean")
	if errCount > 0 {
		lintBadge = errStyle.Render(fmt.Sprintf("✖ %d err · %d warn", errCount, warnCount))
	} else if warnCount > 0 {
		lintBadge = warnStyle.Render(fmt.Sprintf("! %d warn", warnCount))
	}

	title := titleStyle.Render("agy-skills") + mutedStyle.Render("  ·  workspace: "+wsLabel)
	leftTop := title
	rightTop := lintBadge
	pad := maxInt(1, width-lipgloss.Width(leftTop)-lipgloss.Width(rightTop))
	line1 := leftTop + strings.Repeat(" ", pad) + rightTop

	barWidth := 18
	if width < 76 {
		barWidth = 10
	}
	custBar := renderBudgetBar("Customizations", m.summary.CustomizationsUsed, m.summary.CustomizationsLimit, barWidth)
	rulesBar := renderBudgetBar("Rules         ", m.summary.RulesUsed, m.summary.RulesLimit, barWidth)

	counts := mutedStyle.Render(fmt.Sprintf(
		"Skills %d/%d (%d manual) · Plugins %d/%d · Rules %d/%d · Agents %d",
		m.summary.SkillsActive, m.summary.SkillsActive+m.summary.SkillsDisabled, m.summary.SkillsManual,
		m.summary.PluginsActive, m.summary.PluginsActive+m.summary.PluginsDisabled,
		m.summary.RulesActive, m.summary.RulesActive+m.summary.RulesDisabled,
		m.summary.SubagentsActive,
	))

	return strings.Join([]string{line1, custBar, rulesBar, counts}, "\n")
}

func renderBudgetBar(label string, used, limit, barWidth int) string {
	ratio := 0.0
	if limit > 0 {
		ratio = float64(used) / float64(limit)
	}
	filled := int(ratio * float64(barWidth))
	if filled > barWidth {
		filled = barWidth
	}
	if filled < 0 {
		filled = 0
	}

	fillStyle := activeIconStyle
	if ratio >= 0.90 {
		fillStyle = errStyle
	} else if ratio >= 0.70 {
		fillStyle = warnStyle
	}
	bar := fillStyle.Render(strings.Repeat("█", filled)) + mutedStyle.Render(strings.Repeat("░", barWidth-filled))
	pct := ratio * 100
	return fmt.Sprintf("%s [%s] %5d / %d (%.1f%%)", label, bar, used, limit, pct)
}

func (m *Model) renderTabs(width int) string {
	var parts []string
	for i := 0; i < tabCount; i++ {
		label := fmt.Sprintf("%d %s", i+1, tabLabels[i])
		if i == tabLint && len(m.issues) > 0 {
			label = fmt.Sprintf("%d %s(%d)", i+1, tabLabels[i], len(m.issues))
		}
		if i == m.activeTab {
			parts = append(parts, tabActiveStyle.Render(label))
		} else {
			parts = append(parts, tabInactiveStyle.Render(label))
		}
	}
	scopePill := mutedStyle.Render(fmt.Sprintf("Scope: %s  (%d items)", scopeCycle[m.scopeIdx], len(m.filtered)))
	tabs := strings.Join(parts, " ")
	gap := maxInt(1, width-lipgloss.Width(tabs)-lipgloss.Width(scopePill))
	return tabs + strings.Repeat(" ", gap) + scopePill
}

func (m *Model) renderMainPanes(width int) string {
	rows := m.visibleListRows()
	if width < 84 {
		listView := m.renderListPane(width-2, rows, true)
		summary := m.renderCompactSelected(width)
		return listView + "\n" + summary
	}

	leftTotal := width * 46 / 100
	if leftTotal < 38 {
		leftTotal = 38
	}
	rightTotal := width - leftTotal
	leftInner := maxInt(20, leftTotal-4)
	rightInner := maxInt(20, rightTotal-4)

	leftPane := focusedPaneStyle.Width(leftInner).Height(rows).Render(m.renderListContent(leftInner, rows))
	rightPane := paneStyle.Width(rightInner).Height(rows).Render(m.renderDetailContent(rightInner, rows))
	return lipgloss.JoinHorizontal(lipgloss.Top, leftPane, rightPane)
}

func (m *Model) renderListPane(innerWidth, rows int, focused bool) string {
	st := paneStyle
	if focused {
		st = focusedPaneStyle
	}
	return st.Width(maxInt(20, innerWidth-2)).Height(rows).Render(m.renderListContent(maxInt(20, innerWidth-2), rows))
}

func (m *Model) renderListContent(innerWidth, rows int) string {
	if len(m.filtered) == 0 {
		return mutedStyle.Render("No matching items. Press Esc to clear filter or s to switch scope.")
	}

	end := m.listOffset + rows
	if end > len(m.filtered) {
		end = len(m.filtered)
	}

	lines := make([]string, 0, end-m.listOffset)
	for i := m.listOffset; i < end; i++ {
		it := m.filtered[i]
		lines = append(lines, m.renderRow(it, innerWidth, i == m.cursor))
	}
	return strings.Join(lines, "\n")
}

func (m *Model) renderRow(it listItem, innerWidth int, selected bool) string {
	icon := activeIconStyle.Render("●")
	if m.activeTab == tabLint && it.issue != nil {
		if it.issue.Severity == lint.SeverityError {
			icon = errStyle.Render("✖")
		} else {
			icon = warnStyle.Render("!")
		}
	} else if it.overridden {
		icon = warnStyle.Render("~")
	} else if !it.enabled {
		icon = disabledIconStyle.Render("○")
	} else if it.manual {
		icon = manualIconStyle.Render("◐")
	}

	rightTag := ""
	if m.activeTab == tabLint && it.issue != nil {
		rightTag = fmt.Sprintf("[%s]", it.issue.Kind)
	} else {
		rightTag = fmt.Sprintf("%d tok", it.idleTokens)
	}

	kindTag := shortKindTag(it.kind)
	if len(it.issues) > 0 && m.activeTab != tabLint {
		kindTag += "!"
	}

	prefixWidth := 2 + len(kindTag) + 1
	availName := innerWidth - prefixWidth - len(rightTag) - 2
	if availName < 8 {
		availName = 8
	}

	label := it.name
	if it.pluginOwner != "" {
		label = fmt.Sprintf("%s (%s)", it.name, it.pluginOwner)
	}
	label = truncateText(label, availName)

	left := fmt.Sprintf("%s %s %s", icon, mutedStyle.Render(kindTag), label)
	if selected {
		plainLeft := fmt.Sprintf("%s %s %s", plainIcon(it, m.activeTab), kindTag, label)
		pad := maxInt(1, innerWidth-len([]rune(plainLeft))-len(rightTag))
		return selectedRowStyle.Render(plainLeft + strings.Repeat(" ", pad) + rightTag)
	}

	pad := maxInt(1, innerWidth-lipgloss.Width(left)-len(rightTag))
	return left + strings.Repeat(" ", pad) + mutedStyle.Render(rightTag)
}

func (m *Model) renderDetailContent(innerWidth, rows int) string {
	if len(m.filtered) == 0 || m.cursor >= len(m.filtered) {
		return mutedStyle.Render("Select an item to inspect its metadata, token cost, and lint status.")
	}
	it := m.filtered[m.cursor]

	var lines []string
	if it.issue != nil {
		sev := warnStyle.Render("WARNING")
		if it.issue.Severity == lint.SeverityError {
			sev = errStyle.Render("ERROR")
		}
		lines = append(lines, sev+"  "+titleStyle.Render(it.issue.Name))
		lines = append(lines, fmt.Sprintf("Kind:  %s", it.issue.Kind))
		lines = append(lines, "")
		lines = append(lines, wrapText(it.issue.Message, innerWidth)...)
		if it.issue.Path != "" {
			lines = append(lines, "", mutedStyle.Render("Path:"))
			lines = append(lines, wrapText(it.issue.Path, innerWidth)...)
		}
		return clipLines(lines, rows)
	}

	stateStr := activeIconStyle.Render("active")
	if it.overridden {
		stateStr = warnStyle.Render("overridden by workspace")
	} else if !it.enabled {
		stateStr = disabledIconStyle.Render("disabled")
	}

	lines = append(lines, titleStyle.Render(it.displayName)+mutedStyle.Render("  ("+string(it.kind)+")"))
	lines = append(lines, fmt.Sprintf("State:  %s   Source: %s", stateStr, it.source))

	switch {
	case it.skill != nil:
		s := it.skill
		lines = append(lines, fmt.Sprintf("Mode:   %s", it.mode))
		lines = append(lines, fmt.Sprintf("Tokens: %d idle · %d body (%d lines, %d B)", s.IdleTokens, s.BodyTokens, s.Lines, s.SizeBytes))
		if s.Versioned {
			lines = append(lines, "Layout: versioned package")
		}
	case it.plugin != nil:
		p := it.plugin
		ver := p.Version
		if ver == "" {
			ver = "-"
		}
		lines = append(lines, fmt.Sprintf("Ver:    %s   Idle: %d tok", ver, p.IdleTokens))
		lines = append(lines, fmt.Sprintf("Bundle: %d skills · %d agents · %d rules · hooks=%v",
			len(p.Skills), p.AgentCount, p.RuleCount, p.HasHooks))
		if len(p.MCPServers) > 0 {
			lines = append(lines, "MCP:    "+truncateText(strings.Join(p.MCPServers, ", "), maxInt(10, innerWidth-8)))
		}
		if len(p.Skills) > 0 {
			lines = append(lines, "", mutedStyle.Render("Bundled skills:"))
			limit := len(p.Skills)
			if limit > 5 {
				limit = 5
			}
			for i := 0; i < limit; i++ {
				sk := p.Skills[i]
				lines = append(lines, fmt.Sprintf("  • %s (%d tok)", truncateText(sk.Name, maxInt(10, innerWidth-14)), sk.IdleTokens))
			}
			if len(p.Skills) > limit {
				lines = append(lines, mutedStyle.Render(fmt.Sprintf("  … +%d more", len(p.Skills)-limit)))
			}
		}
	case it.rule != nil:
		r := it.rule
		lines = append(lines, fmt.Sprintf("Trigger: %s   Idle: %d tok", it.mode, r.IdleTokens))
		if r.Globs != "" {
			lines = append(lines, "Globs:   "+truncateText(r.Globs, maxInt(10, innerWidth-9)))
		}
		lines = append(lines, fmt.Sprintf("Size:    %d B (expanded %d B / 24000 B)", r.SizeBytes, r.ExpandedBytes))
	case it.subagent != nil:
		a := it.subagent
		lines = append(lines, fmt.Sprintf("Tokens: %d idle", a.IdleTokens))
		if a.Model != "" {
			lines = append(lines, "Model:  "+a.Model)
		}
	}

	if it.description != "" {
		lines = append(lines, "", mutedStyle.Render("Description:"))
		lines = append(lines, wrapText(it.description, innerWidth)...)
	}

	lines = append(lines, "", mutedStyle.Render("Path:"))
	lines = append(lines, wrapText(shortPath(it.path), innerWidth)...)

	if len(it.issues) > 0 {
		lines = append(lines, "", warnStyle.Render("Lint findings:"))
		for _, iss := range it.issues {
			prefix := "!"
			if iss.Severity == lint.SeverityError {
				prefix = "✖"
			}
			lines = append(lines, wrapText(fmt.Sprintf("%s %s", prefix, iss.Message), innerWidth)...)
		}
	}

	return clipLines(lines, rows)
}

func (m *Model) renderCompactSelected(width int) string {
	if len(m.filtered) == 0 || m.cursor >= len(m.filtered) {
		return mutedStyle.Render("No item selected")
	}
	it := m.filtered[m.cursor]
	return truncateText(fmt.Sprintf("%s [%s] %d tok · %s", it.name, it.source, it.idleTokens, it.path), maxInt(20, width))
}

func (m *Model) renderFooter(width int) string {
	keys := strings.Join([]string{
		keyHintStyle.Render("↑↓/jk") + " move",
		keyHintStyle.Render("Space") + " toggle",
		keyHintStyle.Render("d") + " remove",
		keyHintStyle.Render("/") + " filter",
		keyHintStyle.Render("s") + " scope",
		keyHintStyle.Render("Tab/1-6") + " tab",
		keyHintStyle.Render("r") + " refresh",
		keyHintStyle.Render("q") + " quit",
	}, "  ")

	if m.statusMsg == "" {
		return truncateText(keys, width)
	}
	status := activeIconStyle.Render(m.statusMsg)
	if m.statusErr {
		status = errStyle.Render(m.statusMsg)
	}
	return status + "\n" + truncateText(keys, width)
}

func plainIcon(it listItem, tab int) string {
	if tab == tabLint && it.issue != nil {
		if it.issue.Severity == lint.SeverityError {
			return "✖"
		}
		return "!"
	}
	if it.overridden {
		return "~"
	}
	if !it.enabled {
		return "○"
	}
	if it.manual {
		return "◐"
	}
	return "●"
}

func shortKindTag(k discover.Kind) string {
	switch k {
	case discover.KindSkill:
		return "SKL"
	case discover.KindPlugin:
		return "PLG"
	case discover.KindRule:
		return "RUL"
	case discover.KindSubagent:
		return "AGT"
	default:
		return "ITM"
	}
}

func truncateText(s string, max int) string {
	if max <= 0 {
		return ""
	}
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	if max <= 1 {
		return string(runes[:max])
	}
	return string(runes[:max-1]) + "…"
}

func wrapText(s string, width int) []string {
	if width <= 8 {
		return []string{s}
	}
	words := strings.Fields(s)
	if len(words) == 0 {
		return nil
	}
	var lines []string
	cur := words[0]
	for _, w := range words[1:] {
		if len([]rune(cur))+1+len([]rune(w)) <= width {
			cur += " " + w
		} else {
			lines = append(lines, cur)
			cur = w
		}
	}
	lines = append(lines, cur)
	return lines
}

func clipLines(lines []string, maxRows int) string {
	if maxRows <= 0 {
		return ""
	}
	if len(lines) > maxRows {
		lines = append(lines[:maxRows-1], mutedStyle.Render("…"))
	}
	return strings.Join(lines, "\n")
}
