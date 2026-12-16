// Package tui provides a Bubble Tea + Lip Gloss 2-pane interface for agy-skills.
package tui

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/kush-chou/agy-skills/internal/budget"
	"github.com/kush-chou/agy-skills/internal/discover"
	"github.com/kush-chou/agy-skills/internal/lint"
)

const (
	tabAll = iota
	tabSkills
	tabPlugins
	tabRules
	tabAgents
	tabLint
	tabCount
)

var tabLabels = [tabCount]string{
	"All",
	"Skills",
	"Plugins",
	"Rules",
	"Agents",
	"Lint",
}

var scopeCycle = []string{"all", "workspace", "global"}

type listItem struct {
	id          string
	kind        discover.Kind
	name        string
	displayName string
	scope       discover.Scope
	source      string
	pluginOwner string
	path        string
	description string
	mode        string
	enabled     bool
	overridden  bool
	manual      bool
	toggleable  bool
	removable   bool
	idleTokens  int
	bodyTokens  int
	lines       int
	sizeBytes   int64
	issues      []lint.Issue

	skill    *discover.Skill
	plugin   *discover.Plugin
	rule     *discover.Rule
	subagent *discover.Subagent
	issue    *lint.Issue
}

// Model holds Bubble Tea state for the 2-pane customization manager.
type Model struct {
	reg     *discover.Registry
	summary budget.Summary
	issues  []lint.Issue

	allItems []listItem
	filtered []listItem

	activeTab   int
	scopeIdx    int
	cursor      int
	listOffset  int
	filterInput textinput.Model
	filtering   bool

	confirmRemove bool
	removeTarget  *listItem

	statusMsg string
	statusErr bool

	width  int
	height int
}

// NewModel constructs a Model from an initial discovered Registry.
func NewModel(reg *discover.Registry) *Model {
	ti := textinput.New()
	ti.Placeholder = "filter by name, plugin, or description..."
	ti.CharLimit = 120
	ti.Width = 40

	m := &Model{
		reg:         reg,
		filterInput: ti,
		width:       108,
		height:      32,
	}
	m.rebuildFromRegistry()
	return m
}

// Run launches the full-screen Bubble Tea TUI.
func Run(workspaceRoot, homeDir string) error {
	reg, err := discover.Discover(workspaceRoot, homeDir)
	if err != nil {
		return err
	}
	p := tea.NewProgram(NewModel(reg), tea.WithAltScreen())
	_, err = p.Run()
	return err
}

func (m *Model) Init() tea.Cmd {
	return textinput.Blink
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.clampScroll()
		return m, nil

	case tea.KeyMsg:
		if m.confirmRemove {
			return m.handleConfirmKey(msg)
		}
		if m.filtering {
			return m.handleFilterKey(msg)
		}
		return m.handleNormalKey(msg)
	}
	return m, nil
}

func (m *Model) handleConfirmKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "y", "Y":
		tgt := m.removeTarget
		m.confirmRemove = false
		m.removeTarget = nil
		if tgt == nil || m.reg == nil {
			return m, nil
		}
		desc, err := m.reg.Remove(string(tgt.kind), tgt.name, string(tgt.scope))
		if err != nil {
			m.setStatus(err.Error(), true)
			return m, nil
		}
		if err := m.reload(); err != nil {
			m.setStatus(err.Error(), true)
			return m, nil
		}
		m.setStatus("Removed "+desc, false)
		return m, nil

	case "n", "N", "esc", "enter", "q":
		m.confirmRemove = false
		m.removeTarget = nil
		m.setStatus("Cancelled removal", false)
		return m, nil
	}
	return m, nil
}

func (m *Model) handleFilterKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter":
		m.filtering = false
		m.filterInput.Blur()
		return m, nil
	case "esc":
		m.filtering = false
		m.filterInput.SetValue("")
		m.filterInput.Blur()
		m.applyFilter()
		return m, nil
	case "ctrl+c":
		return m, tea.Quit
	}

	var cmd tea.Cmd
	m.filterInput, cmd = m.filterInput.Update(msg)
	m.applyFilter()
	return m, cmd
}

func (m *Model) handleNormalKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit

	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
			m.clampScroll()
		}
	case "down", "j":
		if m.cursor < len(m.filtered)-1 {
			m.cursor++
			m.clampScroll()
		}
	case "g", "home":
		m.cursor = 0
		m.clampScroll()
	case "G", "end":
		if len(m.filtered) > 0 {
			m.cursor = len(m.filtered) - 1
			m.clampScroll()
		}
	case "pgup":
		step := m.visibleListRows()
		if step < 1 {
			step = 5
		}
		m.cursor -= step
		if m.cursor < 0 {
			m.cursor = 0
		}
		m.clampScroll()
	case "pgdown":
		step := m.visibleListRows()
		if step < 1 {
			step = 5
		}
		m.cursor += step
		if m.cursor >= len(m.filtered) {
			m.cursor = maxInt(0, len(m.filtered)-1)
		}
		m.clampScroll()

	case "tab", "right", "l":
		m.activeTab = (m.activeTab + 1) % tabCount
		m.applyFilter()
	case "shift+tab", "left", "h":
		m.activeTab = (m.activeTab - 1 + tabCount) % tabCount
		m.applyFilter()

	case "1", "2", "3", "4", "5", "6":
		idx := int(msg.String()[0] - '1')
		if idx >= 0 && idx < tabCount {
			m.activeTab = idx
			m.applyFilter()
		}

	case "s":
		m.scopeIdx = (m.scopeIdx + 1) % len(scopeCycle)
		m.applyFilter()
		m.setStatus("Scope filter: "+scopeCycle[m.scopeIdx], false)

	case "/":
		m.filtering = true
		m.filterInput.Focus()
		return m, textinput.Blink

	case "esc":
		if m.filterInput.Value() != "" {
			m.filterInput.SetValue("")
			m.applyFilter()
			m.setStatus("Cleared filter", false)
		}

	case "r":
		if err := m.reload(); err != nil {
			m.setStatus(err.Error(), true)
		} else {
			m.setStatus("Refreshed from disk", false)
		}

	case " ":
		m.toggleSelected()

	case "d":
		m.promptRemoveSelected()
	}
	return m, nil
}

func (m *Model) toggleSelected() {
	if len(m.filtered) == 0 || m.cursor >= len(m.filtered) {
		return
	}
	it := m.filtered[m.cursor]
	if !it.toggleable {
		m.setStatus("Item cannot be toggled independently", true)
		return
	}
	if m.reg == nil {
		return
	}
	next := !it.enabled
	desc, err := m.reg.SetEnabled(string(it.kind), it.name, string(it.scope), next)
	if err != nil {
		m.setStatus(err.Error(), true)
		return
	}
	if err := m.reload(); err != nil {
		m.setStatus(err.Error(), true)
		return
	}
	verb := "Enabled "
	if !next {
		verb = "Disabled "
	}
	m.setStatus(verb+desc, false)
}

func (m *Model) promptRemoveSelected() {
	if len(m.filtered) == 0 || m.cursor >= len(m.filtered) {
		return
	}
	it := m.filtered[m.cursor]
	if !it.removable {
		if it.pluginOwner != "" {
			m.setStatus(fmt.Sprintf("%s belongs to plugin %s; remove the plugin instead", it.name, it.pluginOwner), true)
		} else {
			m.setStatus("Item cannot be removed from this view", true)
		}
		return
	}
	cp := it
	m.confirmRemove = true
	m.removeTarget = &cp
}

func (m *Model) reload() error {
	if m.reg == nil {
		return nil
	}
	startDir := m.reg.StartDir
	if startDir == "" {
		startDir = m.reg.WorkspaceRoot
	}
	fresh, err := discover.Discover(startDir, m.reg.HomeDir)
	if err != nil {
		return err
	}
	m.reg = fresh
	m.rebuildFromRegistry()
	return nil
}

func (m *Model) rebuildFromRegistry() {
	m.summary = budget.Summarize(m.reg)
	m.issues = lint.Lint(m.reg)

	issueByKey := map[string][]lint.Issue{}
	for _, iss := range m.issues {
		k := string(iss.Kind) + ":" + iss.Name
		issueByKey[k] = append(issueByKey[k], iss)
	}

	var items []listItem
	if m.reg != nil {
		for i := range m.reg.Skills {
			s := m.reg.Skills[i]
			mode := "auto"
			if s.DisableModelInvocation {
				mode = "manual"
			} else if s.DisableSlashCommand {
				mode = "auto-only"
			}
			src := s.Source
			if src == "" {
				src = string(s.Scope)
			}
			items = append(items, listItem{
				id:          fmt.Sprintf("skill:%s:%s", s.Scope, s.Name),
				kind:        discover.KindSkill,
				name:        s.Name,
				displayName: s.Name,
				scope:       s.Scope,
				source:      src,
				path:        s.File,
				description: s.Description,
				mode:        mode,
				enabled:     s.Enabled,
				overridden:  s.Overridden,
				manual:      s.DisableModelInvocation,
				toggleable:  !s.Overridden,
				removable:   !s.Overridden,
				idleTokens:  s.IdleTokens,
				bodyTokens:  s.BodyTokens,
				lines:       s.Lines,
				sizeBytes:   s.SizeBytes,
				issues:      issueByKey["skill:"+s.Name],
				skill:       &s,
			})
		}

		for i := range m.reg.Plugins {
			p := m.reg.Plugins[i]
			items = append(items, listItem{
				id:          fmt.Sprintf("plugin:%s:%s", p.Scope, p.ID),
				kind:        discover.KindPlugin,
				name:        p.ID,
				displayName: p.DisplayName,
				scope:       p.Scope,
				source:      string(p.Scope),
				path:        p.Path,
				description: p.Description,
				mode:        "plugin",
				enabled:     p.Enabled,
				toggleable:  true,
				removable:   true,
				idleTokens:  p.IdleTokens,
				issues:      issueByKey["plugin:"+p.ID],
				plugin:      &p,
			})
			for j := range p.Skills {
				s := p.Skills[j]
				mode := "auto"
				if s.DisableModelInvocation {
					mode = "manual"
				} else if s.DisableSlashCommand {
					mode = "auto-only"
				}
				items = append(items, listItem{
					id:          fmt.Sprintf("skill:plugin:%s:%s", p.ID, s.Name),
					kind:        discover.KindSkill,
					name:        s.Name,
					displayName: s.Name,
					scope:       p.Scope,
					source:      "plugin:" + p.ID,
					pluginOwner: p.ID,
					path:        s.File,
					description: s.Description,
					mode:        mode,
					enabled:     s.Enabled,
					manual:      s.DisableModelInvocation,
					toggleable:  true,
					removable:   false,
					idleTokens:  s.IdleTokens,
					bodyTokens:  s.BodyTokens,
					lines:       s.Lines,
					sizeBytes:   s.SizeBytes,
					issues:      issueByKey["skill:"+s.Name],
					skill:       &s,
				})
			}
		}

		for i := range m.reg.Rules {
			r := m.reg.Rules[i]
			trig := r.Trigger
			if trig == "" {
				trig = "always_on"
			}
			src := string(r.Scope)
			if r.IsStandalone {
				src += " · standalone"
			}
			items = append(items, listItem{
				id:          fmt.Sprintf("rule:%s:%s", r.Scope, r.Path),
				kind:        discover.KindRule,
				name:        r.Name,
				displayName: r.Title,
				scope:       r.Scope,
				source:      src,
				path:        r.Path,
				description: r.Description,
				mode:        trig,
				enabled:     r.Enabled,
				manual:      trig == "manual",
				toggleable:  true,
				removable:   true,
				idleTokens:  r.IdleTokens,
				sizeBytes:   r.SizeBytes,
				issues:      issueByKey["rule:"+r.Name],
				rule:        &r,
			})
		}

		for _, p := range m.reg.Plugins {
			for j := range p.Rules {
				r := p.Rules[j]
				items = append(items, listItem{
					id:          fmt.Sprintf("rule:plugin:%s:%s", p.ID, r.Name),
					kind:        discover.KindRule,
					name:        r.Name,
					displayName: r.Title,
					scope:       p.Scope,
					source:      "plugin:" + p.ID,
					pluginOwner: p.ID,
					path:        r.Path,
					description: r.Description,
					mode:        "always_on",
					enabled:     r.Enabled,
					toggleable:  false,
					removable:   false,
					idleTokens:  r.IdleTokens,
					sizeBytes:   r.SizeBytes,
					issues:      issueByKey["rule:"+r.Name],
					rule:        &r,
				})
			}
		}

		for i := range m.reg.Subagents {
			a := m.reg.Subagents[i]
			items = append(items, listItem{
				id:          fmt.Sprintf("subagent:%s:%s", a.Scope, a.Name),
				kind:        discover.KindSubagent,
				name:        a.Name,
				displayName: a.Name,
				scope:       a.Scope,
				source:      string(a.Scope),
				path:        a.Path,
				description: a.Description,
				mode:        "agent",
				enabled:     a.Enabled,
				overridden:  a.Overridden,
				toggleable:  !a.Overridden,
				removable:   !a.Overridden,
				idleTokens:  a.IdleTokens,
				subagent:    &a,
			})
		}
		for _, p := range m.reg.Plugins {
			for j := range p.Subagents {
				a := p.Subagents[j]
				items = append(items, listItem{
					id:          fmt.Sprintf("subagent:plugin:%s:%s", p.ID, a.Name),
					kind:        discover.KindSubagent,
					name:        a.Name,
					displayName: a.Name,
					scope:       p.Scope,
					source:      "plugin:" + p.ID,
					pluginOwner: p.ID,
					path:        a.Path,
					description: a.Description,
					mode:        "agent",
					enabled:     a.Enabled,
					toggleable:  false,
					removable:   false,
					idleTokens:  a.IdleTokens,
					subagent:    &a,
				})
			}
		}
	}

	m.allItems = items
	m.applyFilter()
}

func (m *Model) applyFilter() {
	prevID := ""
	if m.cursor >= 0 && m.cursor < len(m.filtered) {
		prevID = m.filtered[m.cursor].id
	}

	query := strings.ToLower(strings.TrimSpace(m.filterInput.Value()))
	wantScope := scopeCycle[m.scopeIdx]

	var out []listItem
	if m.activeTab == tabLint {
		for idx := range m.issues {
			iss := m.issues[idx]
			if query != "" {
				hay := strings.ToLower(iss.Name + " " + string(iss.Kind) + " " + iss.Message + " " + iss.Path)
				if !strings.Contains(hay, query) {
					continue
				}
			}
			issCopy := iss
			out = append(out, listItem{
				id:          fmt.Sprintf("lint:%d:%s", idx, iss.Name),
				kind:        iss.Kind,
				name:        iss.Name,
				displayName: iss.Name,
				source:      iss.Severity,
				path:        iss.Path,
				description: iss.Message,
				mode:        iss.Severity,
				enabled:     iss.Severity != lint.SeverityError,
				issues:      []lint.Issue{issCopy},
				issue:       &issCopy,
			})
		}
	} else {
		for _, it := range m.allItems {
			if !m.matchesTab(it) {
				continue
			}
			if wantScope != "all" && string(it.scope) != wantScope {
				continue
			}
			if query != "" {
				hay := strings.ToLower(it.name + " " + it.displayName + " " + it.source + " " + it.description + " " + string(it.kind))
				if !strings.Contains(hay, query) {
					continue
				}
			}
			out = append(out, it)
		}
	}

	m.filtered = out
	m.cursor = 0
	if prevID != "" {
		for i, it := range m.filtered {
			if it.id == prevID {
				m.cursor = i
				break
			}
		}
	}
	m.clampScroll()
}

func (m *Model) matchesTab(it listItem) bool {
	switch m.activeTab {
	case tabAll:
		return true
	case tabSkills:
		return it.kind == discover.KindSkill
	case tabPlugins:
		return it.kind == discover.KindPlugin
	case tabRules:
		return it.kind == discover.KindRule
	case tabAgents:
		return it.kind == discover.KindSubagent
	default:
		return true
	}
}

func (m *Model) visibleListRows() int {
	width := m.effectiveWidth()
	used := lineCount(m.renderHeader(width)) +
		lineCount(m.renderTabs(width)) +
		lineCount(m.renderFooter(width)) +
		2 // pane top + bottom borders

	if bar := m.renderActionBar(width); bar != "" {
		used += lineCount(bar)
	}
	if width < 84 {
		used++ // compact selected summary line
	}

	rows := m.height - used
	if rows < 3 {
		rows = 3
	}
	return rows
}

func (m *Model) effectiveWidth() int {
	if m.width < 40 {
		return 40
	}
	return m.width
}

func lineCount(s string) int {
	if s == "" {
		return 0
	}
	return strings.Count(s, "\n") + 1
}

func (m *Model) clampScroll() {
	if len(m.filtered) == 0 {
		m.cursor = 0
		m.listOffset = 0
		return
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
	if m.cursor >= len(m.filtered) {
		m.cursor = len(m.filtered) - 1
	}
	rows := m.visibleListRows()
	if m.cursor < m.listOffset {
		m.listOffset = m.cursor
	}
	if m.cursor >= m.listOffset+rows {
		m.listOffset = m.cursor - rows + 1
	}
	if m.listOffset < 0 {
		m.listOffset = 0
	}
}

func (m *Model) setStatus(msg string, isErr bool) {
	m.statusMsg = msg
	m.statusErr = isErr
}

func shortPath(p string) string {
	if p == "" {
		return "-"
	}
	return filepath.Clean(p)
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
