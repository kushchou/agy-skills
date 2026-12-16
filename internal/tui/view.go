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
	width := m.effectiveWidth()

	var sections []string
	sections = append(sections, m.renderHeader(width))
	sections = append(sections, m.renderTabs(width))
	if bar := m.renderActionBar(width); bar != "" {
		sections = append(sections, bar)
	}
	sections = append(sections, m.renderMainPanes(width))
	sections = append(sections, m.renderFooter(width))

	out := strings.Join(sections, "\n")
	if m.height > 0 {
		lines := strings.Split(out, "\n")
		if len(lines) > m.height {
			lines = lines[:m.height]
			out = strings.Join(lines, "\n")
		}
	}
	return out
}

func (m *Model) renderActionBar(width int) string {
	if m.confirmRemove && m.removeTarget != nil {
		msg := fmt.Sprintf("Remove %s %q from disk and config? [y] Yes, delete  [n/Esc] Cancel", m.removeTarget.kind, m.removeTarget.name)
		boxW := maxInt(20, width-2)
		innerW := maxInt(16, boxW-2)
		return confirmBannerStyle.Width(boxW).MaxWidth(width).Render(truncateText(msg, innerW))
	}
	if m.filtering || m.filterInput.Value() != "" {
		prefix := keyHintStyle.Render("Filter (/): ")
		suffix := mutedStyle.Render("  (Enter keep · Esc clear)")
		if !m.filtering {
			suffix = mutedStyle.Render("  (/ edit · Esc clear)")
		}
		line := prefix + m.filterInput.View() + suffix
		return lipgloss.NewStyle().MaxWidth(width).Render(line)
	}
	return ""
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

	wsPlain := truncateText("  ·  "+wsLabel, maxInt(8, width-lipgloss.Width(lintBadge)-12))
	leftTop := titleStyle.Render("agy-skills") + mutedStyle.Render(wsPlain)
	pad := maxInt(1, width-lipgloss.Width(leftTop)-lipgloss.Width(lintBadge))
	line1 := lipgloss.NewStyle().MaxWidth(width).Render(leftTop + strings.Repeat(" ", pad) + lintBadge)

	barWidth := 18
	if width < 70 {
		barWidth = 10
	}
	custBar := lipgloss.NewStyle().MaxWidth(width).Render(renderBudgetBar("Customizations", m.summary.CustomizationsUsed, m.summary.CustomizationsLimit, barWidth))
	rulesBar := lipgloss.NewStyle().MaxWidth(width).Render(renderBudgetBar("Rules         ", m.summary.RulesUsed, m.summary.RulesLimit, barWidth))

	countsPlain := fmt.Sprintf(
		"Skills %d/%d (%d manual) · Plugins %d/%d · Rules %d/%d · Agents %d",
		m.summary.SkillsActive, m.summary.SkillsActive+m.summary.SkillsDisabled, m.summary.SkillsManual,
		m.summary.PluginsActive, m.summary.PluginsActive+m.summary.PluginsDisabled,
		m.summary.RulesActive, m.summary.RulesActive+m.summary.RulesDisabled,
		m.summary.SubagentsActive,
	)
	counts := mutedStyle.Render(truncateText(countsPlain, width))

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
	compact := width < 78
	for i := 0; i < tabCount; i++ {
		label := fmt.Sprintf("%d:%s", i+1, tabLabels[i])
		if compact {
			label = fmt.Sprintf("%d:%s", i+1, tabLabels[i][:minInt(3, len(tabLabels[i]))])
		}
		if i == tabLint && len(m.issues) > 0 {
			label = fmt.Sprintf("%s(%d)", label, len(m.issues))
		}
		if i == m.activeTab {
			parts = append(parts, tabActiveStyle.Render(label))
		} else {
			parts = append(parts, tabInactiveStyle.Render(label))
		}
	}
	tabs := strings.Join(parts, "")
	scopePill := mutedStyle.Render(fmt.Sprintf("Scope: %s (%d)", scopeCycle[m.scopeIdx], len(m.filtered)))
	if lipgloss.Width(tabs)+lipgloss.Width(scopePill)+1 <= width {
		gap := width - lipgloss.Width(tabs) - lipgloss.Width(scopePill)
		return tabs + strings.Repeat(" ", gap) + scopePill
	}
	return lipgloss.NewStyle().MaxWidth(width).Render(tabs)
}

func (m *Model) renderMainPanes(width int) string {
	rows := m.visibleListRows()
	if width < 84 {
		boxW := maxInt(20, width-2)
		contentW := maxInt(16, boxW-2) // Padding(0, 1) takes 2 cols inside Width
		listBox := focusedPaneStyle.Width(boxW).Height(rows).MaxWidth(width).MaxHeight(rows + 2).
			Render(m.renderListContent(contentW, rows))
		summary := m.renderCompactSelected(width)
		return listBox + "\n" + summary
	}

	leftOuter := width * 46 / 100
	if leftOuter < 36 {
		leftOuter = 36
	}
	rightOuter := width - leftOuter

	leftBoxW := maxInt(20, leftOuter-2)
	leftContentW := maxInt(16, leftBoxW-2)
	rightBoxW := maxInt(20, rightOuter-2)
	rightContentW := maxInt(16, rightBoxW-2)

	leftPane := focusedPaneStyle.Width(leftBoxW).Height(rows).MaxWidth(leftOuter).MaxHeight(rows + 2).
		Render(m.renderListContent(leftContentW, rows))
	rightPane := paneStyle.Width(rightBoxW).Height(rows).MaxWidth(rightOuter).MaxHeight(rows + 2).
		Render(m.renderDetailContent(rightContentW, rows))
	return lipgloss.JoinHorizontal(lipgloss.Top, leftPane, rightPane)
}

func (m *Model) renderListContent(contentW, rows int) string {
	if len(m.filtered) == 0 {
		return clipLines(wrapText("No matching items. Press Esc to clear filter or s to switch scope.", contentW), rows)
	}

	end := m.listOffset + rows
	if end > len(m.filtered) {
		end = len(m.filtered)
	}

	lines := make([]string, 0, end-m.listOffset)
	for i := m.listOffset; i < end; i++ {
		it := m.filtered[i]
		lines = append(lines, m.renderRow(it, contentW, i == m.cursor))
	}
	return strings.Join(lines, "\n")
}

func (m *Model) renderRow(it listItem, contentW int, selected bool) string {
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
	} else if contentW < 34 {
		rightTag = fmt.Sprintf("%dt", it.idleTokens)
	} else {
		rightTag = fmt.Sprintf("%d tok", it.idleTokens)
	}

	kindTag := shortKindTag(it.kind)
	if len(it.issues) > 0 && m.activeTab != tabLint {
		kindTag += "!"
	}

	// icon (1) + space (1) + kindTag + space (1) + label + gap (>=1) + rightTag
	prefixCols := 2 + lipgloss.Width(kindTag) + 1
	rightCols := lipgloss.Width(rightTag)
	availName := contentW - prefixCols - rightCols - 1
	if availName < 6 {
		availName = 6
	}

	label := it.name
	if it.pluginOwner != "" {
		label = fmt.Sprintf("%s (%s)", it.name, it.pluginOwner)
	}
	label = truncateText(label, availName)

	if selected {
		plainLeft := fmt.Sprintf("%s %s %s", plainIcon(it, m.activeTab), kindTag, label)
		gap := maxInt(1, contentW-lipgloss.Width(plainLeft)-rightCols)
		row := truncateText(plainLeft+strings.Repeat(" ", gap)+rightTag, contentW)
		return selectedRowStyle.Width(contentW).MaxWidth(contentW).Render(row)
	}

	left := fmt.Sprintf("%s %s %s", icon, mutedStyle.Render(kindTag), label)
	gap := maxInt(1, contentW-lipgloss.Width(left)-rightCols)
	row := left + strings.Repeat(" ", gap) + mutedStyle.Render(rightTag)
	return lipgloss.NewStyle().MaxWidth(contentW).Render(row)
}

func (m *Model) renderDetailContent(contentW, rows int) string {
	if len(m.filtered) == 0 || m.cursor >= len(m.filtered) {
		return clipLines(wrapText("Select an item to inspect its metadata, token cost, and lint status.", contentW), rows)
	}
	it := m.filtered[m.cursor]

	var lines []string
	if it.issue != nil {
		sev := warnStyle.Render("WARNING")
		if it.issue.Severity == lint.SeverityError {
			sev = errStyle.Render("ERROR")
		}
		lines = append(lines, lipgloss.NewStyle().MaxWidth(contentW).Render(sev+"  "+titleStyle.Render(truncateText(it.issue.Name, maxInt(8, contentW-10)))))
		lines = append(lines, fmt.Sprintf("Kind:  %s", it.issue.Kind))
		lines = append(lines, "")
		lines = append(lines, wrapText(it.issue.Message, contentW)...)
		if it.issue.Path != "" {
			lines = append(lines, "", mutedStyle.Render("Path:"))
			lines = append(lines, wrapText(it.issue.Path, contentW)...)
		}
		return clipLines(lines, rows)
	}

	stateStr := activeIconStyle.Render("active")
	if it.overridden {
		stateStr = warnStyle.Render("overridden by workspace")
	} else if !it.enabled {
		stateStr = disabledIconStyle.Render("disabled")
	}

	headerLine := titleStyle.Render(truncateText(it.displayName, maxInt(8, contentW-len(string(it.kind))-4))) + mutedStyle.Render(" ("+string(it.kind)+")")
	lines = append(lines, lipgloss.NewStyle().MaxWidth(contentW).Render(headerLine))
	lines = append(lines, lipgloss.NewStyle().MaxWidth(contentW).Render(fmt.Sprintf("State:  %s   Source: %s", stateStr, it.source)))

	switch {
	case it.skill != nil:
		s := it.skill
		lines = append(lines, wrapText(fmt.Sprintf("Mode:   %s", it.mode), contentW)...)
		lines = append(lines, wrapText(fmt.Sprintf("Tokens: %d idle · %d body (%d lines, %d B)", s.IdleTokens, s.BodyTokens, s.Lines, s.SizeBytes), contentW)...)
		if s.Versioned {
			lines = append(lines, "Layout: versioned package")
		}
	case it.plugin != nil:
		p := it.plugin
		ver := p.Version
		if ver == "" {
			ver = "-"
		}
		lines = append(lines, wrapText(fmt.Sprintf("Ver:    %s   Idle: %d tok", ver, p.IdleTokens), contentW)...)
		lines = append(lines, wrapText(fmt.Sprintf("Bundle: %d skills · %d agents · %d rules · hooks=%v",
			len(p.Skills), p.AgentCount, p.RuleCount, p.HasHooks), contentW)...)
		if len(p.MCPServers) > 0 {
			lines = append(lines, wrapText("MCP:    "+strings.Join(p.MCPServers, ", "), contentW)...)
		}
		if len(p.Skills) > 0 {
			lines = append(lines, "", mutedStyle.Render("Bundled skills:"))
			limit := minInt(5, len(p.Skills))
			for i := 0; i < limit; i++ {
				sk := p.Skills[i]
				lines = append(lines, fmt.Sprintf("  • %s (%d tok)", truncateText(sk.Name, maxInt(8, contentW-14)), sk.IdleTokens))
			}
			if len(p.Skills) > limit {
				lines = append(lines, mutedStyle.Render(fmt.Sprintf("  … +%d more", len(p.Skills)-limit)))
			}
		}
	case it.rule != nil:
		r := it.rule
		lines = append(lines, wrapText(fmt.Sprintf("Trigger: %s   Idle: %d tok", it.mode, r.IdleTokens), contentW)...)
		if r.Globs != "" {
			lines = append(lines, wrapText("Globs:   "+r.Globs, contentW)...)
		}
		lines = append(lines, wrapText(fmt.Sprintf("Size:    %d B (expanded %d B / 24000 B)", r.SizeBytes, r.ExpandedBytes), contentW)...)
	case it.subagent != nil:
		a := it.subagent
		lines = append(lines, fmt.Sprintf("Tokens: %d idle", a.IdleTokens))
		if a.Model != "" {
			lines = append(lines, wrapText("Model:  "+a.Model, contentW)...)
		}
	}

	if it.description != "" {
		lines = append(lines, "", mutedStyle.Render("Description:"))
		lines = append(lines, wrapText(it.description, contentW)...)
	}

	lines = append(lines, "", mutedStyle.Render("Path:"))
	lines = append(lines, wrapText(shortPath(it.path), contentW)...)

	if len(it.issues) > 0 {
		lines = append(lines, "", warnStyle.Render("Lint findings:"))
		for _, iss := range it.issues {
			prefix := "!"
			if iss.Severity == lint.SeverityError {
				prefix = "✖"
			}
			lines = append(lines, wrapText(fmt.Sprintf("%s %s", prefix, iss.Message), contentW)...)
		}
	}

	return clipLines(lines, rows)
}

func (m *Model) renderCompactSelected(width int) string {
	if len(m.filtered) == 0 || m.cursor >= len(m.filtered) {
		return mutedStyle.Render("No item selected")
	}
	it := m.filtered[m.cursor]
	plain := fmt.Sprintf("%s [%s] %d tok · %s", it.name, it.source, it.idleTokens, it.path)
	return mutedStyle.Render(truncateText(plain, width))
}

func (m *Model) renderFooter(width int) string {
	hints := []struct {
		key  string
		desc string
	}{
		{"↑↓/jk", "move"},
		{"Space", "toggle"},
		{"d", "remove"},
		{"/", "filter"},
		{"s", "scope"},
		{"Tab/1-6", "tab"},
		{"r", "refresh"},
		{"q", "quit"},
	}

	var kept []string
	curWidth := 0
	for _, h := range hints {
		part := keyHintStyle.Render(h.key) + " " + h.desc
		pw := lipgloss.Width(part)
		sep := 0
		if len(kept) > 0 {
			sep = 2
		}
		if curWidth+sep+pw > width {
			break
		}
		kept = append(kept, part)
		curWidth += sep + pw
	}
	keyBar := lipgloss.NewStyle().MaxWidth(width).Render(strings.Join(kept, "  "))

	if m.statusMsg == "" {
		return keyBar
	}
	plainMsg := truncateText(m.statusMsg, width)
	status := activeIconStyle.Render(plainMsg)
	if m.statusErr {
		status = errStyle.Render(plainMsg)
	}
	return status + "\n" + keyBar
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

// wrapText wraps words cleanly and hard-breaks long unbroken tokens (such as file paths)
// so no line ever exceeds width columns.
func wrapText(s string, width int) []string {
	if width <= 4 {
		return []string{truncateText(s, maxInt(1, width))}
	}
	words := strings.Fields(s)
	if len(words) == 0 {
		return nil
	}
	var lines []string
	cur := ""

	pushLong := func(w string) {
		runes := []rune(w)
		for len(runes) > width {
			lines = append(lines, string(runes[:width]))
			runes = runes[width:]
		}
		cur = string(runes)
	}

	for _, w := range words {
		if cur == "" {
			if len([]rune(w)) > width {
				pushLong(w)
			} else {
				cur = w
			}
			continue
		}
		if len([]rune(cur))+1+len([]rune(w)) <= width {
			cur += " " + w
			continue
		}
		lines = append(lines, cur)
		cur = ""
		if len([]rune(w)) > width {
			pushLong(w)
		} else {
			cur = w
		}
	}
	if cur != "" {
		lines = append(lines, cur)
	}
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

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
