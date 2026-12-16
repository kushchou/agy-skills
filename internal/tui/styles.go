package tui

import "github.com/charmbracelet/lipgloss"

var (
	colorAccent   = lipgloss.AdaptiveColor{Light: "#2F71E3", Dark: "#2F71E3"}
	colorEnabled  = lipgloss.AdaptiveColor{Light: "#5FD787", Dark: "#5FD787"}
	colorDisabled = lipgloss.AdaptiveColor{Light: "#DE5555", Dark: "#DE5555"}
	colorGreen    = lipgloss.AdaptiveColor{Light: "#15803D", Dark: "#4ADE80"}
	colorCyan    = lipgloss.AdaptiveColor{Light: "#0369A1", Dark: "#38BDF8"}
	colorAmber   = lipgloss.AdaptiveColor{Light: "#B45309", Dark: "#FBBF24"}
	colorRed     = lipgloss.AdaptiveColor{Light: "#B91C1C", Dark: "#F87171"}
	colorMuted   = lipgloss.AdaptiveColor{Light: "#6B7280", Dark: "#9CA3AF"}
	colorBorder  = lipgloss.AdaptiveColor{Light: "#D1D5DB", Dark: "#374151"}
	colorSelect  = lipgloss.AdaptiveColor{Light: "#DBEAFE", Dark: "#1D2D44"}
	colorSelectF = lipgloss.AdaptiveColor{Light: "#111827", Dark: "#F9FAFB"}

	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorAccent)

	mutedStyle = lipgloss.NewStyle().
			Foreground(colorMuted)

	okStyle = lipgloss.NewStyle().
			Foreground(colorGreen).
			Bold(true)

	activeIconStyle = lipgloss.NewStyle().
			Foreground(colorEnabled).
			Bold(true)

	manualIconStyle = lipgloss.NewStyle().
			Foreground(colorCyan).
			Bold(true)

	disabledIconStyle = lipgloss.NewStyle().
				Foreground(colorDisabled).
				Bold(true)

	warnStyle = lipgloss.NewStyle().
			Foreground(colorAmber).
			Bold(true)

	errStyle = lipgloss.NewStyle().
			Foreground(colorRed).
			Bold(true)

	tabActiveStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorSelectF).
			Background(colorAccent).
			Padding(0, 1)

	tabInactiveStyle = lipgloss.NewStyle().
				Foreground(colorMuted).
				Padding(0, 1)

	paneStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorBorder).
			Padding(0, 1)

	focusedPaneStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(colorAccent).
				Padding(0, 1)

	selectedRowStyle = lipgloss.NewStyle().
				Background(colorSelect).
				Foreground(colorSelectF).
				Bold(true)

	keyHintStyle = lipgloss.NewStyle().
			Foreground(colorAccent).
			Bold(true)

	confirmBannerStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(colorRed).
				Padding(0, 1).
				Bold(true)
)
