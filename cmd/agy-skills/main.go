package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/kushchou/agy-skills/internal/budget"
	"github.com/kushchou/agy-skills/internal/discover"
	"github.com/kushchou/agy-skills/internal/lint"
	"github.com/kushchou/agy-skills/internal/tui"
)

var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

type globalOpts struct {
	workspace   string
	homeDir     string
	jsonOut     bool
	showVersion bool
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	opts, rest, showHelp, err := extractGlobalOpts(args)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 2
	}
	if showHelp {
		printUsage(stdout)
		return 0
	}
	if opts.showVersion || (len(rest) > 0 && rest[0] == "version") {
		fmt.Fprintf(stdout, "agy-skills %s (%s, %s)\n", version, commit, date)
		return 0
	}

	home := opts.homeDir
	if home == "" {
		h, err := os.UserHomeDir()
		if err != nil {
			fmt.Fprintf(stderr, "error resolving home dir: %v\n", err)
			return 1
		}
		home = h
	}

	reg, err := discover.Discover(opts.workspace, home)
	if err != nil {
		fmt.Fprintf(stderr, "error discovering customizations: %v\n", err)
		return 1
	}

	if len(rest) == 0 {
		if !opts.jsonOut && isStdoutTTY(stdout) {
			if err := tui.Run(opts.workspace, home); err != nil {
				fmt.Fprintf(stderr, "error running TUI: %v\n", err)
				return 1
			}
			return 0
		}
		return cmdStatus(reg, opts.jsonOut, stdout)
	}

	cmd := rest[0]
	subArgs := rest[1:]

	switch cmd {
	case "tui":
		if err := tui.Run(opts.workspace, home); err != nil {
			fmt.Fprintf(stderr, "error running TUI: %v\n", err)
			return 1
		}
		return 0
	case "status":
		return cmdStatus(reg, opts.jsonOut, stdout)
	case "list":
		return cmdList(reg, subArgs, opts.jsonOut, stdout, stderr)
	case "info":
		return cmdInfo(reg, subArgs, opts.jsonOut, stdout, stderr)
	case "enable":
		return cmdToggle(reg, subArgs, true, opts.jsonOut, stdout, stderr)
	case "disable":
		return cmdToggle(reg, subArgs, false, opts.jsonOut, stdout, stderr)
	case "remove":
		return cmdRemove(reg, subArgs, opts.jsonOut, stdout, stderr)
	case "lint":
		return cmdLint(reg, subArgs, opts.jsonOut, stdout, stderr)
	case "help":
		printUsage(stdout)
		return 0
	default:
		fmt.Fprintf(stderr, "unknown command %q\n\n", cmd)
		printUsage(stderr)
		return 2
	}
}

func extractGlobalOpts(args []string) (globalOpts, []string, bool, error) {
	var opts globalOpts
	var rest []string
	var showHelp bool

	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--json":
			opts.jsonOut = true
		case arg == "-h" || arg == "--help":
			showHelp = true
		case arg == "-v" || arg == "--version":
			opts.showVersion = true
		case arg == "-w" || arg == "--workspace":
			if i+1 >= len(args) {
				return opts, nil, false, fmt.Errorf("flag %s requires a directory path", arg)
			}
			i++
			opts.workspace = args[i]
		case strings.HasPrefix(arg, "--workspace="):
			opts.workspace = strings.TrimPrefix(arg, "--workspace=")
		case strings.HasPrefix(arg, "-w="):
			opts.workspace = strings.TrimPrefix(arg, "-w=")
		case arg == "--home":
			if i+1 >= len(args) {
				return opts, nil, false, fmt.Errorf("flag --home requires a directory path")
			}
			i++
			opts.homeDir = args[i]
		case strings.HasPrefix(arg, "--home="):
			opts.homeDir = strings.TrimPrefix(arg, "--home=")
		default:
			rest = append(rest, arg)
		}
	}
	return opts, rest, showHelp, nil
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, `agy-skills — Antigravity customization manager (read-only discovery, config.json / agy toggles)

Usage:
  agy-skills [flags] <command> [command flags]

Commands:
  tui                    Launch interactive Bubble Tea 2-pane TUI (default on a TTY)
  status                 Show separate Customizations and Rules 20k token budgets
  list                   List skills, rules, plugins, and subagents
  info <name>            Show full metadata and lint issues for an item
  enable <name>          Enable an item (uses agy plugin for global plugins, else config.json)
  disable <name>         Disable an item (uses agy plugin for global plugins, else config.json)
  remove <name> --yes    Delete item from disk and remove its config.json entry
  lint                   Run compliance checks on skills, rules, plugins, and budgets
  version                Print build version information

Global flags:
  -w, --workspace <dir>  Workspace root (defaults to auto-detected repo root)
      --json             Output machine-readable JSON
  -v, --version          Print version and exit`)
}

func cmdStatus(reg *discover.Registry, jsonOut bool, stdout io.Writer) int {
	sum := budget.Summarize(reg)
	issues := lint.Lint(reg)
	errCount, warnCount := countIssues(issues)

	if jsonOut {
		payload := map[string]any{
			"workspace_root": reg.WorkspaceRoot,
			"budget":         sum,
			"lint_errors":    errCount,
			"lint_warnings":  warnCount,
		}
		return writeJSON(stdout, payload)
	}

	fmt.Fprintln(stdout, "Antigravity Customizations Status")
	if reg.WorkspaceRoot != "" {
		fmt.Fprintf(stdout, "Workspace:       %s\n", reg.WorkspaceRoot)
	} else {
		fmt.Fprintln(stdout, "Workspace:       (none — global only)")
	}
	fmt.Fprintf(stdout, "Customizations:  %s %d / %d tokens (%.1f%%)\n",
		gaugeBar(sum.CustomizationsUsed, sum.CustomizationsLimit, 20),
		sum.CustomizationsUsed, sum.CustomizationsLimit, pct(sum.CustomizationsUsed, sum.CustomizationsLimit))
	fmt.Fprintf(stdout, "Rules:           %s %d / %d tokens (%.1f%%)\n",
		gaugeBar(sum.RulesUsed, sum.RulesLimit, 20),
		sum.RulesUsed, sum.RulesLimit, pct(sum.RulesUsed, sum.RulesLimit))

	fmt.Fprintln(stdout)
	fmt.Fprintf(stdout, "  Skills:     %d active, %d disabled (%d manual/0-tok)\n", sum.SkillsActive, sum.SkillsDisabled, sum.SkillsManual)
	fmt.Fprintf(stdout, "  Plugins:    %d active (%d skills, ~%d tok), %d disabled\n", sum.PluginsActive, sum.PluginSkills, sum.PluginSkillsTokens, sum.PluginsDisabled)
	fmt.Fprintf(stdout, "  Rules:      %d active (~%d tok), %d disabled\n", sum.RulesActive, sum.RulesUsed, sum.RulesDisabled)
	fmt.Fprintf(stdout, "  Subagents:  %d active (~%d tok), %d disabled\n", sum.SubagentsActive, sum.SubagentsTokens, sum.SubagentsDisabled)
	fmt.Fprintf(stdout, "  Lint:       %d error(s), %d warning(s)\n", errCount, warnCount)

	if len(sum.TopCustomizations) > 0 {
		fmt.Fprintf(stdout, "  Top eviction risk: %s\n", formatTopContributors(sum.TopCustomizations, 3))
	}
	if len(sum.TopRules) > 0 {
		fmt.Fprintf(stdout, "  Top rule load:     %s\n", formatTopContributors(sum.TopRules, 3))
	}
	return 0
}

func formatTopContributors(items []budget.Contributor, max int) string {
	n := len(items)
	if n > max {
		n = max
	}
	parts := make([]string, 0, n)
	for i := 0; i < n; i++ {
		parts = append(parts, fmt.Sprintf("%s (~%d tok)", items[i].Name, items[i].Tokens))
	}
	return strings.Join(parts, ", ")
}

func cmdList(reg *discover.Registry, args []string, jsonOut bool, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("list", flag.ContinueOnError)
	fs.SetOutput(stderr)
	kindFilter := fs.String("kind", "all", "Filter by kind: all|skills|rules|plugins|subagents")
	scopeFilter := fs.String("scope", "all", "Filter by scope: all|workspace|global")
	if err := fs.Parse(reorderFlags(args, map[string]bool{"kind": true, "scope": true})); err != nil {
		return 2
	}

	wantKind := strings.ToLower(strings.TrimSpace(*kindFilter))
	wantScope := strings.ToLower(strings.TrimSpace(*scopeFilter))

	type row struct {
		Kind       string `json:"kind"`
		Name       string `json:"name"`
		State      string `json:"state"`
		Location   string `json:"location"`
		Mode       string `json:"mode"`
		IdleTokens int    `json:"idle_tokens"`
	}

	var rows []row
	matchScope := func(s discover.Scope) bool {
		return wantScope == "all" || wantScope == string(s)
	}

	if wantKind == "all" || wantKind == "skills" || wantKind == "skill" {
		for _, s := range reg.Skills {
			if !matchScope(s.Scope) {
				continue
			}
			rows = append(rows, row{
				Kind:       "skill",
				Name:       s.Name,
				State:      stateLabel(s.Enabled, s.Overridden),
				Location:   skillLocationLabel(s),
				Mode:       skillModeLabel(s),
				IdleTokens: s.IdleTokens,
			})
		}
	}

	if wantKind == "all" || wantKind == "plugins" || wantKind == "plugin" {
		for _, p := range reg.Plugins {
			if !matchScope(p.Scope) {
				continue
			}
			rows = append(rows, row{
				Kind:       "plugin",
				Name:       p.ID,
				State:      stateLabel(p.Enabled, false),
				Location:   fmt.Sprintf("%s (%s)", p.Scope, pluginComponentsLabel(p)),
				Mode:       "plugin",
				IdleTokens: p.IdleTokens,
			})
		}
	}

	if wantKind == "all" || wantKind == "rules" || wantKind == "rule" {
		for _, r := range reg.Rules {
			if !matchScope(r.Scope) {
				continue
			}
			rows = append(rows, row{
				Kind:       "rule",
				Name:       r.Name,
				State:      stateLabel(r.Enabled, false),
				Location:   ruleLocationLabel(r),
				Mode:       emptyDefault(r.Trigger, "always_on"),
				IdleTokens: r.IdleTokens,
			})
		}
		for _, p := range reg.Plugins {
			if !matchScope(p.Scope) {
				continue
			}
			for _, r := range p.Rules {
				rows = append(rows, row{
					Kind:       "rule",
					Name:       r.Name,
					State:      stateLabel(r.Enabled, false),
					Location:   "plugin:" + p.ID,
					Mode:       emptyDefault(r.Trigger, "always_on"),
					IdleTokens: r.IdleTokens,
				})
			}
		}
	}

	if wantKind == "all" || wantKind == "subagents" || wantKind == "subagent" {
		for _, a := range reg.Subagents {
			if !matchScope(a.Scope) {
				continue
			}
			rows = append(rows, row{
				Kind:       "subagent",
				Name:       a.Name,
				State:      stateLabel(a.Enabled, a.Overridden),
				Location:   string(a.Scope),
				Mode:       "agent",
				IdleTokens: a.IdleTokens,
			})
		}
		for _, p := range reg.Plugins {
			if !matchScope(p.Scope) {
				continue
			}
			for _, a := range p.Subagents {
				rows = append(rows, row{
					Kind:       "subagent",
					Name:       a.Name,
					State:      stateLabel(a.Enabled, false),
					Location:   "plugin:" + p.ID,
					Mode:       "agent",
					IdleTokens: a.IdleTokens,
				})
			}
		}
	}

	if jsonOut {
		return writeJSON(stdout, map[string]any{"items": rows})
	}

	tw := tabwriter.NewWriter(stdout, 0, 2, 2, ' ', 0)
	fmt.Fprintln(tw, "KIND\tNAME\tSTATE\tSCOPE/PLUGIN\tMODE\tIDLE TOK")
	for _, r := range rows {
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%d\n", r.Kind, r.Name, r.State, r.Location, r.Mode, r.IdleTokens)
	}
	_ = tw.Flush()
	return 0
}

func skillLocationLabel(s discover.Skill) string {
	if s.Source != "" && s.Source != string(s.Scope) {
		return fmt.Sprintf("%s (%s)", s.Scope, s.Source)
	}
	return string(s.Scope)
}

func skillModeLabel(s discover.Skill) string {
	if s.DisableModelInvocation {
		return "manual"
	}
	if s.DisableSlashCommand {
		return "auto-only"
	}
	return "auto"
}

func ruleLocationLabel(r discover.Rule) string {
	if r.IsStandalone {
		return fmt.Sprintf("%s (standalone)", r.Scope)
	}
	return string(r.Scope)
}

func pluginComponentsLabel(p discover.Plugin) string {
	parts := []string{fmt.Sprintf("%ds", len(p.Skills))}
	if p.AgentCount > 0 {
		parts = append(parts, fmt.Sprintf("%da", p.AgentCount))
	}
	if p.RuleCount > 0 {
		parts = append(parts, fmt.Sprintf("%dr", p.RuleCount))
	}
	if len(p.MCPServers) > 0 {
		parts = append(parts, fmt.Sprintf("%dmcp", len(p.MCPServers)))
	}
	if p.HasHooks {
		parts = append(parts, "hooks")
	}
	return strings.Join(parts, "/")
}

func cmdInfo(reg *discover.Registry, args []string, jsonOut bool, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("info", flag.ContinueOnError)
	fs.SetOutput(stderr)
	kindFilter := fs.String("kind", "", "Optional kind: skill|rule|plugin|subagent")
	scopeFilter := fs.String("scope", "", "Optional scope: workspace|global")
	if err := fs.Parse(reorderFlags(args, map[string]bool{"kind": true, "scope": true})); err != nil {
		return 2
	}
	if fs.NArg() < 1 {
		fmt.Fprintln(stderr, "usage: agy-skills info <name> [--kind ...] [--scope ...]")
		return 2
	}
	name := fs.Arg(0)
	wantKind := strings.ToLower(strings.TrimSpace(*kindFilter))
	wantScope := strings.ToLower(strings.TrimSpace(*scopeFilter))

	allIssues := lint.Lint(reg)
	filterIssues := func(k discover.Kind, n string) []lint.Issue {
		var out []lint.Issue
		for _, iss := range allIssues {
			if iss.Kind == k && iss.Name == n {
				out = append(out, iss)
			}
		}
		return out
	}

	if wantKind == "" || wantKind == "skill" {
		for _, s := range reg.Skills {
			if (wantScope == "" || wantScope == string(s.Scope)) && (s.Name == name || s.DirName == name) {
				issues := filterIssues(discover.KindSkill, s.Name)
				if jsonOut {
					return writeJSON(stdout, map[string]any{"kind": "skill", "item": s, "issues": issues})
				}
				printSkillInfo(stdout, s, issues)
				return 0
			}
		}
		for _, p := range reg.Plugins {
			if wantScope != "" && wantScope != string(p.Scope) {
				continue
			}
			for _, s := range p.Skills {
				if s.Name == name || s.DirName == name {
					issues := filterIssues(discover.KindSkill, s.Name)
					if jsonOut {
						return writeJSON(stdout, map[string]any{"kind": "skill", "item": s, "issues": issues})
					}
					printSkillInfo(stdout, s, issues)
					return 0
				}
			}
		}
	}

	if wantKind == "" || wantKind == "plugin" {
		for _, p := range reg.Plugins {
			if (wantScope == "" || wantScope == string(p.Scope)) && (p.ID == name || p.ManifestName == name) {
				issues := filterIssues(discover.KindPlugin, p.ID)
				if jsonOut {
					return writeJSON(stdout, map[string]any{"kind": "plugin", "item": p, "issues": issues})
				}
				fmt.Fprintf(stdout, "Plugin:       %s (%s)\n", p.ID, p.DisplayName)
				fmt.Fprintf(stdout, "Scope:        %s\n", p.Scope)
				fmt.Fprintf(stdout, "Version:      %s\n", emptyDefault(p.Version, "-"))
				fmt.Fprintf(stdout, "State:        %s\n", stateLabel(p.Enabled, false))
				fmt.Fprintf(stdout, "Components:   %d skills, %d agents, %d rules, hooks=%v, mcp=%v\n",
					len(p.Skills), p.AgentCount, p.RuleCount, p.HasHooks, p.MCPServers)
				fmt.Fprintf(stdout, "Idle tokens:  %d\n", p.IdleTokens)
				fmt.Fprintf(stdout, "Path:         %s\n", p.Path)
				if p.Description != "" {
					fmt.Fprintf(stdout, "Description:  %s\n", p.Description)
				}
				printItemIssues(stdout, issues)
				return 0
			}
		}
	}

	if wantKind == "" || wantKind == "rule" {
		for _, r := range reg.Rules {
			stem := strings.TrimSuffix(r.Name, ".md")
			if (wantScope == "" || wantScope == string(r.Scope)) && (r.Name == name || stem == name || r.Title == name) {
				issues := filterIssues(discover.KindRule, r.Name)
				if jsonOut {
					return writeJSON(stdout, map[string]any{"kind": "rule", "item": r, "issues": issues})
				}
				printRuleInfo(stdout, r, issues)
				return 0
			}
		}
		for _, p := range reg.Plugins {
			if wantScope != "" && wantScope != string(p.Scope) {
				continue
			}
			for _, r := range p.Rules {
				stem := strings.TrimSuffix(r.Name, ".md")
				if r.Name == name || stem == name || r.Title == name {
					issues := filterIssues(discover.KindRule, r.Name)
					if jsonOut {
						return writeJSON(stdout, map[string]any{"kind": "rule", "item": r, "issues": issues})
					}
					printRuleInfo(stdout, r, issues)
					return 0
				}
			}
		}
	}

	if wantKind == "" || wantKind == "subagent" {
		for _, a := range reg.Subagents {
			if (wantScope == "" || wantScope == string(a.Scope)) && a.Name == name {
				if jsonOut {
					return writeJSON(stdout, map[string]any{"kind": "subagent", "item": a})
				}
				fmt.Fprintf(stdout, "Subagent:     %s\n", a.Name)
				fmt.Fprintf(stdout, "Scope:        %s\n", a.Scope)
				fmt.Fprintf(stdout, "State:        %s\n", stateLabel(a.Enabled, a.Overridden))
				fmt.Fprintf(stdout, "Idle tokens:  %d\n", a.IdleTokens)
				fmt.Fprintf(stdout, "Path:         %s\n", a.Path)
				return 0
			}
		}
	}

	fmt.Fprintf(stderr, "not found: %s\n", name)
	return 1
}

func printRuleInfo(stdout io.Writer, r discover.Rule, issues []lint.Issue) {
	fmt.Fprintf(stdout, "Rule:         %s (%s)\n", r.Name, r.Title)
	fmt.Fprintf(stdout, "Scope:        %s\n", ruleLocationLabel(r))
	if r.Plugin != "" {
		fmt.Fprintf(stdout, "Plugin:       %s\n", r.Plugin)
	}
	fmt.Fprintf(stdout, "State:        %s\n", stateLabel(r.Enabled, false))
	fmt.Fprintf(stdout, "Trigger:      %s\n", emptyDefault(r.Trigger, "-"))
	if r.Globs != "" {
		fmt.Fprintf(stdout, "Globs:        %s\n", r.Globs)
	}
	fmt.Fprintf(stdout, "Idle tokens:  %d\n", r.IdleTokens)
	fmt.Fprintf(stdout, "Size:         %d bytes (expanded %d bytes)\n", r.SizeBytes, r.ExpandedBytes)
	fmt.Fprintf(stdout, "Path:         %s\n", r.Path)
	printItemIssues(stdout, issues)
}

func cmdToggle(reg *discover.Registry, args []string, enabled bool, jsonOut bool, stdout, stderr io.Writer) int {
	verb := "enable"
	past := "Enabled"
	if !enabled {
		verb = "disable"
		past = "Disabled"
	}

	fs := flag.NewFlagSet(verb, flag.ContinueOnError)
	fs.SetOutput(stderr)
	kindFilter := fs.String("kind", "", "Optional kind: skill|rule|plugin|subagent")
	scopeFilter := fs.String("scope", "", "Optional scope: workspace|global")
	if err := fs.Parse(reorderFlags(args, map[string]bool{"kind": true, "scope": true})); err != nil {
		return 2
	}
	if fs.NArg() < 1 {
		fmt.Fprintf(stderr, "usage: agy-skills %s <name> [--kind ...] [--scope ...]\n", verb)
		return 2
	}

	desc, err := reg.SetEnabled(*kindFilter, fs.Arg(0), *scopeFilter, enabled)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}

	if jsonOut {
		return writeJSON(stdout, map[string]any{"action": verb, "target": desc, "enabled": enabled})
	}
	fmt.Fprintf(stdout, "%s %s\n", past, desc)
	return 0
}

func cmdRemove(reg *discover.Registry, args []string, jsonOut bool, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("remove", flag.ContinueOnError)
	fs.SetOutput(stderr)
	kindFilter := fs.String("kind", "", "Optional kind: skill|rule|plugin|subagent")
	scopeFilter := fs.String("scope", "", "Optional scope: workspace|global")
	yes := fs.Bool("yes", false, "Confirm permanent deletion from disk and config.json")
	if err := fs.Parse(reorderFlags(args, map[string]bool{"kind": true, "scope": true})); err != nil {
		return 2
	}
	if fs.NArg() < 1 {
		fmt.Fprintln(stderr, "usage: agy-skills remove <name> --yes [--kind ...] [--scope ...]")
		return 2
	}
	if !*yes {
		fmt.Fprintln(stderr, "refusing to delete without --yes (removes files from disk and entry from config.json)")
		return 2
	}

	desc, err := reg.Remove(*kindFilter, fs.Arg(0), *scopeFilter)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}

	if jsonOut {
		return writeJSON(stdout, map[string]any{"action": "remove", "target": desc})
	}
	fmt.Fprintf(stdout, "Removed %s\n", desc)
	return 0
}

func cmdLint(reg *discover.Registry, args []string, jsonOut bool, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("lint", flag.ContinueOnError)
	fs.SetOutput(stderr)
	includePlugins := fs.Bool("include-plugins", false, "Include bundled plugin skills and rules in lint output")
	if err := fs.Parse(reorderFlags(args, map[string]bool{})); err != nil {
		return 2
	}

	issues := lint.LintWithOptions(reg, lint.Options{IncludePluginComponents: *includePlugins})
	errCount, warnCount := countIssues(issues)

	if jsonOut {
		_ = writeJSON(stdout, map[string]any{
			"errors":   errCount,
			"warnings": warnCount,
			"issues":   issues,
		})
		if errCount > 0 {
			return 1
		}
		return 0
	}

	if len(issues) == 0 {
		fmt.Fprintln(stdout, "✔ All skills, rules, plugins, and budgets passed lint.")
		return 0
	}

	for _, sev := range []string{lint.SeverityError, lint.SeverityWarning} {
		for _, iss := range issues {
			if iss.Severity != sev {
				continue
			}
			tag := "WARN "
			if sev == lint.SeverityError {
				tag = "ERROR"
			}
			if iss.Path != "" {
				fmt.Fprintf(stdout, "[%s] (%s) %s: %s\n        %s\n", tag, iss.Kind, iss.Name, iss.Message, iss.Path)
			} else {
				fmt.Fprintf(stdout, "[%s] (%s) %s: %s\n", tag, iss.Kind, iss.Name, iss.Message)
			}
		}
	}

	fmt.Fprintf(stdout, "\nSummary: %d error(s), %d warning(s)\n", errCount, warnCount)
	if errCount > 0 {
		return 1
	}
	return 0
}

func printSkillInfo(stdout io.Writer, s discover.Skill, issues []lint.Issue) {
	mode := "auto (model-invoked + /slash)"
	if s.DisableModelInvocation {
		mode = "manual (disable-model-invocation: true)"
	} else if s.DisableSlashCommand {
		mode = "auto-only (disable-slash-command: true)"
	}
	fmt.Fprintf(stdout, "Skill:        %s\n", s.Name)
	fmt.Fprintf(stdout, "Scope:        %s\n", skillLocationLabel(s))
	if s.Plugin != "" {
		fmt.Fprintf(stdout, "Plugin:       %s\n", s.Plugin)
	}
	fmt.Fprintf(stdout, "State:        %s\n", stateLabel(s.Enabled, s.Overridden))
	fmt.Fprintf(stdout, "Invocation:   %s\n", mode)
	fmt.Fprintf(stdout, "Idle tokens:  %d\n", s.IdleTokens)
	fmt.Fprintf(stdout, "Body tokens:  %d (%d lines, %d bytes, body %d bytes)\n", s.BodyTokens, s.Lines, s.SizeBytes, s.BodyBytes)
	fmt.Fprintf(stdout, "Path:         %s\n", s.File)
	if s.Description != "" {
		fmt.Fprintf(stdout, "Description:  %s\n", s.Description)
	}
	printItemIssues(stdout, issues)
}

func printItemIssues(stdout io.Writer, issues []lint.Issue) {
	if len(issues) == 0 {
		fmt.Fprintln(stdout, "Lint:         ✔ clean")
		return
	}
	fmt.Fprintln(stdout, "Lint:")
	for _, iss := range issues {
		fmt.Fprintf(stdout, "  - [%s] %s\n", iss.Severity, iss.Message)
	}
}

func countIssues(issues []lint.Issue) (errs, warns int) {
	for _, iss := range issues {
		if iss.Severity == lint.SeverityError {
			errs++
		} else {
			warns++
		}
	}
	return errs, warns
}

func stateLabel(enabled, overridden bool) string {
	if overridden {
		return "overridden"
	}
	if enabled {
		return "active"
	}
	return "disabled"
}

func gaugeBar(used, limit, width int) string {
	if limit <= 0 || width <= 0 {
		return ""
	}
	filled := used * width / limit
	if filled > width {
		filled = width
	}
	if filled < 0 {
		filled = 0
	}
	return "[" + strings.Repeat("█", filled) + strings.Repeat("░", width-filled) + "]"
}

func pct(used, limit int) float64 {
	if limit <= 0 {
		return 0
	}
	return float64(used) * 100 / float64(limit)
}

func emptyDefault(s, fallback string) string {
	if strings.TrimSpace(s) == "" {
		return fallback
	}
	return s
}

func reorderFlags(args []string, valueFlags map[string]bool) []string {
	var flags, pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			pos = append(pos, args[i:]...)
			break
		}
		if strings.HasPrefix(a, "-") && a != "-" {
			flags = append(flags, a)
			name := strings.TrimLeft(a, "-")
			if !strings.Contains(name, "=") && valueFlags[name] && i+1 < len(args) {
				i++
				flags = append(flags, args[i])
			}
			continue
		}
		pos = append(pos, a)
	}
	return append(flags, pos...)
}

func isStdoutTTY(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	info, err := f.Stat()
	if err != nil {
		return false
	}
	return (info.Mode() & os.ModeCharDevice) != 0
}

func writeJSON(w io.Writer, v any) int {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil && !errors.Is(err, os.ErrClosed) {
		return 1
	}
	return 0
}
