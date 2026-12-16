package discover

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/kush-chou/agy-skills/internal/config"
)

const maxRuleBytesCap = 24000

var (
	dotDirNames     = []string{".agents", ".agent", "_agents", "_agent"}
	atIncludeRe     = regexp.MustCompile(`@\[[^\]]*\]\(([^)\s]+)\)`)
	fencedCodeBlock = regexp.MustCompile("(?s)```.*?```")
	semverRe        = regexp.MustCompile(`^v?(\d+)\.(\d+)\.(\d+)$`)
)

type pluginManifest struct {
	Name        string `json:"name"`
	DisplayName string `json:"displayName"`
	Version     string `json:"version"`
	Description string `json:"description"`
	Disabled    bool   `json:"disabled"`
	Skills      any    `json:"skills"`
}

type mcpConfigFile struct {
	MCPServers map[string]any `json:"mcpServers"`
}

// FindWorkspaceRoot walks upward from startDir looking for .git or .jj (or fallback .agents/.gemini).
// It never returns homeDir itself.
func FindWorkspaceRoot(startDir, homeDir string) string {
	wsRoot, _ := CollectWorkspaceDirs(startDir, homeDir)
	return wsRoot
}

// CollectWorkspaceDirs walks upward from startDir to the repo root (.git or .jj),
// stopping before homeDir. Returned dirs are ordered closest-to-startDir first.
func CollectWorkspaceDirs(startDir, homeDir string) (string, []string) {
	curr := resolvePath(startDir)
	home := resolvePath(homeDir)
	if curr == "" || curr == home {
		return "", nil
	}

	var walked []string
	for {
		if curr == home {
			break
		}
		walked = append(walked, curr)
		if exists(filepath.Join(curr, ".git")) || exists(filepath.Join(curr, ".jj")) {
			return curr, walked
		}
		parent := filepath.Dir(curr)
		if parent == curr {
			break
		}
		curr = parent
	}

	// Not inside a git/jj repo: treat startDir as workspace only if it has customization markers.
	if hasWorkspaceMarker(startDir) {
		return resolvePath(startDir), []string{resolvePath(startDir)}
	}
	return "", nil
}

func hasWorkspaceMarker(dir string) bool {
	if dir == "" {
		return false
	}
	for _, m := range append(append([]string{}, dotDirNames...), ".gemini", "AGENTS.md", "GEMINI.md") {
		if exists(filepath.Join(dir, m)) {
			return true
		}
	}
	return false
}

// Discover performs strictly read-only discovery across workspace ancestors and global scopes.
func Discover(workspaceRoot, homeDir string) (*Registry, error) {
	home := resolvePath(homeDir)
	var realHome string
	if h, err := os.UserHomeDir(); err == nil {
		realHome = resolvePath(h)
	}
	if home == "" {
		home = realHome
	}

	startDir := workspaceRoot
	if startDir == "" {
		if cwd, err := os.Getwd(); err == nil {
			startDir = cwd
		}
	}
	wsRoot, ancestorDirs := CollectWorkspaceDirs(startDir, home)

	globalCfgDir := filepath.Join(home, ".gemini", "config")
	_, agyErr := exec.LookPath("agy")
	reg := &Registry{
		StartDir:        resolvePath(startDir),
		WorkspaceRoot:   wsRoot,
		HomeDir:         home,
		GlobalConfigDir: globalCfgDir,
		UseAgyCLI:       realHome != "" && home == realHome && agyErr == nil,
	}

	var wsCfg map[string]any
	if wsRoot != "" {
		var err error
		wsCfg, err = config.Read(config.WorkspacePath(wsRoot))
		if err != nil {
			return nil, err
		}
	}
	glCfg, err := config.Read(config.GlobalPath(home))
	if err != nil {
		return nil, err
	}

	// Collect manifests from ancestor .agents dirs and global ~/.gemini/config/.
	wsDotDirs := collectDotDirs(ancestorDirs)
	skillManifests := loadManifestSet(manifestFiles(wsDotDirs, globalCfgDir, "skills.json"), wsRoot, home)
	ruleManifests := loadManifestSet(manifestFiles(wsDotDirs, globalCfgDir, "rules.json"), wsRoot, home)
	agentManifests := loadManifestSet(manifestFiles(wsDotDirs, globalCfgDir, "agents.json"), wsRoot, home)
	pluginManifestFiles := manifestFiles(wsDotDirs, globalCfgDir, "plugins.json")
	pluginManifestFiles = append(pluginManifestFiles, filepath.Join(home, ".gemini", "plugins.json"))
	pluginManifests := loadManifestSet(pluginManifestFiles, wsRoot, home)

	// 1. Skills: workspace (ancestors + manifests) -> global (~/.gemini/config/skills + manifests -> ~/.agents/skills).
	seenSkillNames := map[string]bool{}
	seenSkillPaths := map[string]bool{}

	var wsSkillDirs []string
	for _, d := range wsDotDirs {
		wsSkillDirs = append(wsSkillDirs, filepath.Join(d, "skills"))
	}
	for _, anc := range ancestorDirs {
		wsSkillDirs = append(wsSkillDirs, filepath.Join(anc, ".gemini", "skills"))
	}
	wsSkills := discoverSkillDirs(wsSkillDirs, ScopeWorkspace, "workspace", "", skillManifests.globalExclude, seenSkillNames, seenSkillPaths)
	wsSkills = append(wsSkills, discoverSkillsFromManifest(skillManifests, ScopeWorkspace, "manifest", wsRoot, seenSkillNames, seenSkillPaths)...)
	for i := range wsSkills {
		wsSkills[i].Enabled = config.IsEnabled(wsCfg, config.SectionSkills, wsSkills[i].Name)
	}

	glSkillsPrimary := discoverSkillDirs([]string{filepath.Join(globalCfgDir, "skills")}, ScopeGlobal, "global", "", skillManifests.globalExclude, nil, seenSkillPaths)
	glSkillsCross := discoverSkillDirs([]string{filepath.Join(home, ".agents", "skills")}, ScopeGlobal, "agents", "", skillManifests.globalExclude, nil, seenSkillPaths)
	glSkillsManifest := discoverSkillsFromManifest(skillManifests, ScopeGlobal, "manifest", wsRoot, nil, seenSkillPaths)

	var glSkills []Skill
	glSeenGlobal := map[string]bool{}
	for _, candidate := range append(append(glSkillsPrimary, glSkillsManifest...), glSkillsCross...) {
		if glSeenGlobal[candidate.Name] {
			continue
		}
		glSeenGlobal[candidate.Name] = true
		if seenSkillNames[candidate.Name] {
			candidate.Overridden = true
			candidate.Enabled = false
		} else {
			candidate.Enabled = config.IsEnabled(glCfg, config.SectionSkills, candidate.Name)
		}
		glSkills = append(glSkills, candidate)
	}
	reg.Skills = append(wsSkills, glSkills...)

	// 2. Rules (cumulative — never marked Overridden).
	seenRulePaths := map[string]bool{}
	for _, anc := range ancestorDirs {
		for _, fn := range []string{"AGENTS.md", "GEMINI.md"} {
			p := filepath.Join(anc, fn)
			if r, ok := loadStandaloneRule(p, ScopeWorkspace, "workspace", home, seenRulePaths); ok {
				r.Enabled = config.IsEnabled(wsCfg, config.SectionRules, r.Name)
				reg.Rules = append(reg.Rules, r)
			}
		}
	}
	for _, d := range wsDotDirs {
		for _, fn := range []string{"AGENTS.md", "GEMINI.md"} {
			p := filepath.Join(d, fn)
			if r, ok := loadStandaloneRule(p, ScopeWorkspace, "workspace", home, seenRulePaths); ok {
				r.Enabled = config.IsEnabled(wsCfg, config.SectionRules, r.Name)
				reg.Rules = append(reg.Rules, r)
			}
		}
	}
	var wsRuleDirs []string
	for _, d := range wsDotDirs {
		wsRuleDirs = append(wsRuleDirs, filepath.Join(d, "rules"))
	}
	for _, anc := range ancestorDirs {
		wsRuleDirs = append(wsRuleDirs, filepath.Join(anc, ".gemini", "rules"))
	}
	for _, r := range discoverModularRules(wsRuleDirs, ScopeWorkspace, "workspace", home, ruleManifests.globalExclude, seenRulePaths) {
		r.Enabled = config.IsEnabled(wsCfg, config.SectionRules, r.Name)
		reg.Rules = append(reg.Rules, r)
	}
	for _, r := range discoverRulesFromManifest(ruleManifests, ScopeWorkspace, wsRoot, home, seenRulePaths) {
		r.Enabled = config.IsEnabled(wsCfg, config.SectionRules, r.Name)
		reg.Rules = append(reg.Rules, r)
	}

	for _, p := range []string{
		filepath.Join(home, ".gemini", "AGENTS.md"),
		filepath.Join(home, ".gemini", "GEMINI.md"),
		filepath.Join(globalCfgDir, "AGENTS.md"),
		filepath.Join(globalCfgDir, "GEMINI.md"),
	} {
		if r, ok := loadStandaloneRule(p, ScopeGlobal, "global", home, seenRulePaths); ok {
			r.Enabled = config.IsEnabled(glCfg, config.SectionRules, r.Name)
			reg.Rules = append(reg.Rules, r)
		}
	}
	for _, r := range discoverModularRules([]string{filepath.Join(globalCfgDir, "rules")}, ScopeGlobal, "global", home, ruleManifests.globalExclude, seenRulePaths) {
		r.Enabled = config.IsEnabled(glCfg, config.SectionRules, r.Name)
		reg.Rules = append(reg.Rules, r)
	}
	for _, r := range discoverRulesFromManifest(ruleManifests, ScopeGlobal, wsRoot, home, seenRulePaths) {
		r.Enabled = config.IsEnabled(glCfg, config.SectionRules, r.Name)
		reg.Rules = append(reg.Rules, r)
	}

	// 3. Subagents (workspace overrides global by name).
	seenAgentPaths := map[string]bool{}
	seenAgentNames := map[string]bool{}
	var wsAgentDirs []string
	for _, d := range wsDotDirs {
		wsAgentDirs = append(wsAgentDirs, filepath.Join(d, "agents"))
	}
	for _, anc := range ancestorDirs {
		wsAgentDirs = append(wsAgentDirs, filepath.Join(anc, ".gemini", "agents"))
	}
	wsSubagents := discoverSubagentDirs(wsAgentDirs, ScopeWorkspace, "", agentManifests.globalExclude, seenAgentNames, seenAgentPaths)
	wsSubagents = append(wsSubagents, discoverSubagentsFromManifest(agentManifests, ScopeWorkspace, wsRoot, seenAgentNames, seenAgentPaths)...)
	for i := range wsSubagents {
		wsSubagents[i].Enabled = config.IsEnabled(wsCfg, config.SectionSubagents, wsSubagents[i].Name)
	}

	glSubagentsRaw := discoverSubagentDirs([]string{filepath.Join(globalCfgDir, "agents")}, ScopeGlobal, "", agentManifests.globalExclude, nil, seenAgentPaths)
	glSubagentsRaw = append(glSubagentsRaw, discoverSubagentsFromManifest(agentManifests, ScopeGlobal, wsRoot, nil, seenAgentPaths)...)
	var glSubagents []Subagent
	glSeenAgents := map[string]bool{}
	for _, a := range glSubagentsRaw {
		if glSeenAgents[a.Name] {
			continue
		}
		glSeenAgents[a.Name] = true
		if seenAgentNames[a.Name] {
			a.Overridden = true
			a.Enabled = false
		} else {
			a.Enabled = config.IsEnabled(glCfg, config.SectionSubagents, a.Name)
		}
		glSubagents = append(glSubagents, a)
	}
	reg.Subagents = append(wsSubagents, glSubagents...)

	// 4. Plugins (workspace .agents/plugins + global ~/.gemini/config/plugins + manifests).
	seenPluginPaths := map[string]bool{}
	for _, d := range wsDotDirs {
		reg.Plugins = append(reg.Plugins, discoverPluginsInDir(filepath.Join(d, "plugins"), ScopeWorkspace, home, wsCfg, pluginManifests.globalExclude, seenPluginPaths)...)
	}
	reg.Plugins = append(reg.Plugins, discoverPluginsInDir(filepath.Join(globalCfgDir, "plugins"), ScopeGlobal, home, glCfg, pluginManifests.globalExclude, seenPluginPaths)...)
	reg.Plugins = append(reg.Plugins, discoverPluginsFromManifest(pluginManifests, wsRoot, home, wsCfg, glCfg, seenPluginPaths)...)

	return reg, nil
}

// SetEnabled updates enabled state via `agy plugin` for global plugins (when UseAgyCLI)
// or atomically in config.json for skills, rules, subagents, and workspace/test plugins.
func (r *Registry) SetEnabled(kind, name, scope string, enabled bool) (string, error) {
	targetKind, targetName, targetScope, cfgPath, _, _, err := r.lookup(kind, name, scope)
	if err != nil {
		return "", err
	}

	if targetKind == KindPlugin && targetScope == ScopeGlobal && r.UseAgyCLI {
		sub := "enable"
		if !enabled {
			sub = "disable"
		}
		if out, err := exec.Command("agy", "plugin", sub, targetName).CombinedOutput(); err != nil {
			return "", fmt.Errorf("agy plugin %s %s failed: %w (%s)", sub, targetName, err, strings.TrimSpace(string(out)))
		}
		return fmt.Sprintf("%s %q (%s via agy)", targetKind, targetName, targetScope), nil
	}

	cfg, err := config.Read(cfgPath)
	if err != nil {
		return "", err
	}
	config.SetEnabled(cfg, sectionForKind(targetKind), targetName, enabled)
	if err := config.WriteAtomic(cfgPath, cfg); err != nil {
		return "", err
	}

	return fmt.Sprintf("%s %q (%s)", targetKind, targetName, targetScope), nil
}

// Remove deletes the item from disk and removes its key from config.json
// (or delegates global plugin uninstall to `agy plugin uninstall` when UseAgyCLI is true).
func (r *Registry) Remove(kind, name, scope string) (string, error) {
	targetKind, targetName, targetScope, cfgPath, targetPath, pluginOwner, err := r.lookup(kind, name, scope)
	if err != nil {
		return "", err
	}
	if pluginOwner != "" {
		return "", fmt.Errorf("skill %q belongs to plugin %q; remove the plugin instead", targetName, pluginOwner)
	}

	if targetKind == KindPlugin && targetScope == ScopeGlobal && r.UseAgyCLI {
		if out, err := exec.Command("agy", "plugin", "uninstall", targetName).CombinedOutput(); err != nil {
			return "", fmt.Errorf("agy plugin uninstall %s failed: %w (%s)", targetName, err, strings.TrimSpace(string(out)))
		}
		return fmt.Sprintf("%s %q (%s via agy)", targetKind, targetName, targetScope), nil
	}

	if targetKind == KindSkill || targetKind == KindPlugin {
		if err := os.RemoveAll(targetPath); err != nil {
			return "", err
		}
	} else {
		if err := os.Remove(targetPath); err != nil {
			return "", err
		}
	}

	cfg, err := config.Read(cfgPath)
	if err != nil {
		return "", err
	}
	if config.DeleteEntry(cfg, sectionForKind(targetKind), targetName) {
		if err := config.WriteAtomic(cfgPath, cfg); err != nil {
			return "", err
		}
	}

	return fmt.Sprintf("%s %q (%s)", targetKind, targetName, targetScope), nil
}

func (r *Registry) lookup(kind, name, scope string) (Kind, string, Scope, string, string, string, error) {
	wantKind := Kind(strings.ToLower(strings.TrimSpace(kind)))
	wantScope := Scope(strings.ToLower(strings.TrimSpace(scope)))

	matchScope := func(s Scope) bool {
		return wantScope == "" || wantScope == s
	}

	if wantKind == "" || wantKind == KindSkill {
		for _, s := range r.Skills {
			if matchScope(s.Scope) && (s.Name == name || s.DirName == name) {
				return KindSkill, s.Name, s.Scope, r.configPathForScope(s.Scope), s.Path, "", nil
			}
		}
		for _, p := range r.Plugins {
			for _, s := range p.Skills {
				if matchScope(p.Scope) && (s.Name == name || s.DirName == name) {
					return KindSkill, s.Name, p.Scope, r.configPathForScope(p.Scope), s.Path, p.ID, nil
				}
			}
		}
	}

	if wantKind == "" || wantKind == KindPlugin {
		for _, p := range r.Plugins {
			if matchScope(p.Scope) && (p.ID == name || p.ManifestName == name) {
				return KindPlugin, p.ID, p.Scope, r.configPathForScope(p.Scope), p.Path, "", nil
			}
		}
	}

	if wantKind == "" || wantKind == KindRule {
		for _, rule := range r.Rules {
			stem := strings.TrimSuffix(rule.Name, filepath.Ext(rule.Name))
			if matchScope(rule.Scope) && (rule.Name == name || stem == name || rule.Title == name) {
				return KindRule, rule.Name, rule.Scope, r.configPathForScope(rule.Scope), rule.Path, "", nil
			}
		}
	}

	if wantKind == "" || wantKind == KindSubagent {
		for _, a := range r.Subagents {
			base := filepath.Base(a.Path)
			stem := strings.TrimSuffix(base, filepath.Ext(base))
			if matchScope(a.Scope) && (a.Name == name || base == name || stem == name) {
				return KindSubagent, a.Name, a.Scope, r.configPathForScope(a.Scope), a.Path, "", nil
			}
		}
	}

	if wantKind != "" {
		return "", "", "", "", "", "", fmt.Errorf("%s %q not found", wantKind, name)
	}
	return "", "", "", "", "", "", fmt.Errorf("customization %q not found", name)
}

func (r *Registry) configPathForScope(s Scope) string {
	if s == ScopeWorkspace && r.WorkspaceRoot != "" {
		return config.WorkspacePath(r.WorkspaceRoot)
	}
	return config.GlobalPath(r.HomeDir)
}

func sectionForKind(k Kind) string {
	switch k {
	case KindSkill:
		return config.SectionSkills
	case KindRule:
		return config.SectionRules
	case KindPlugin:
		return config.SectionPlugins
	case KindSubagent:
		return config.SectionSubagents
	default:
		return ""
	}
}

func collectDotDirs(ancestorDirs []string) []string {
	var out []string
	for _, anc := range ancestorDirs {
		for _, name := range dotDirNames {
			d := filepath.Join(anc, name)
			if isDirFollowingSymlink(d) {
				out = append(out, d)
			}
		}
	}
	return out
}

func manifestFiles(wsDotDirs []string, globalCfgDir, filename string) []string {
	var out []string
	for _, d := range wsDotDirs {
		out = append(out, filepath.Join(d, filename))
	}
	out = append(out, filepath.Join(globalCfgDir, filename))
	return out
}

func discoverSkillDirs(dirs []string, scope Scope, source, pluginID string, globalExclude []string, seenNames, seenPaths map[string]bool) []Skill {
	var out []Skill
	for _, base := range dirs {
		entries, err := os.ReadDir(base)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if strings.HasPrefix(entry.Name(), ".") {
				continue
			}
			itemPath := filepath.Join(base, entry.Name())
			if !isDirFollowingSymlink(itemPath) {
				continue
			}
			if isExcludedByGlobal(entry.Name(), entry.Name(), itemPath, false, globalExclude) {
				continue
			}
			skillFile, versioned := resolveSkillEntry(itemPath)
			if skillFile == "" {
				continue
			}
			realPath := evalOrClean(filepath.Dir(skillFile))
			if seenPaths != nil {
				if seenPaths[realPath] {
					continue
				}
				seenPaths[realPath] = true
			}

			sk := loadSkillFile(filepath.Dir(skillFile), skillFile, entry.Name(), scope, source, pluginID, versioned)
			if seenNames != nil {
				if seenNames[sk.Name] {
					continue
				}
				seenNames[sk.Name] = true
			}
			out = append(out, sk)
		}
	}
	return out
}

func discoverSkillsFromManifest(cm collectedManifests, scope Scope, source, wsRoot string, seenNames, seenPaths map[string]bool) []Skill {
	var out []Skill
	for _, tgt := range cm.targets {
		inWorkspace := wsRoot != "" && isSubpath(tgt.baseDir, wsRoot)
		if (scope == ScopeWorkspace && !inWorkspace) || (scope == ScopeGlobal && inWorkspace) {
			continue
		}
		if skillFile, versioned := resolveSkillEntry(tgt.baseDir); skillFile != "" {
			dirName := filepath.Base(tgt.baseDir)
			if !isIncludedByTarget(tgt, dirName, dirName, tgt.baseDir, false, cm.globalExclude) {
				continue
			}
			realPath := evalOrClean(filepath.Dir(skillFile))
			if seenPaths[realPath] {
				continue
			}
			seenPaths[realPath] = true
			sk := loadSkillFile(filepath.Dir(skillFile), skillFile, dirName, scope, source, "", versioned)
			if seenNames != nil {
				if seenNames[sk.Name] {
					continue
				}
				seenNames[sk.Name] = true
			}
			out = append(out, sk)
			continue
		}

		entries, err := os.ReadDir(tgt.baseDir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if strings.HasPrefix(entry.Name(), ".") {
				continue
			}
			itemPath := filepath.Join(tgt.baseDir, entry.Name())
			if !isDirFollowingSymlink(itemPath) {
				continue
			}
			if !isIncludedByTarget(tgt, entry.Name(), entry.Name(), itemPath, false, cm.globalExclude) {
				continue
			}
			skillFile, versioned := resolveSkillEntry(itemPath)
			if skillFile == "" {
				continue
			}
			realPath := evalOrClean(filepath.Dir(skillFile))
			if seenPaths[realPath] {
				continue
			}
			seenPaths[realPath] = true
			sk := loadSkillFile(filepath.Dir(skillFile), skillFile, entry.Name(), scope, source, "", versioned)
			if seenNames != nil {
				if seenNames[sk.Name] {
					continue
				}
				seenNames[sk.Name] = true
			}
			out = append(out, sk)
		}
	}
	return out
}

func resolveSkillEntry(dir string) (string, bool) {
	direct := filepath.Join(dir, "SKILL.md")
	if isFileFollowingSymlink(direct) {
		return direct, false
	}

	// Versioned skill layout: <package>/<version>/SKILL.md (prefer "stable", else highest SemVer).
	stable := filepath.Join(dir, "stable", "SKILL.md")
	if isFileFollowingSymlink(stable) {
		return stable, true
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", false
	}
	type verCand struct {
		major, minor, patch int
		skillFile           string
	}
	var cands []verCand
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		maj, min, pat, ok := parseSemver(e.Name())
		if !ok {
			continue
		}
		sf := filepath.Join(dir, e.Name(), "SKILL.md")
		if isFileFollowingSymlink(sf) {
			cands = append(cands, verCand{maj, min, pat, sf})
		}
	}
	if len(cands) == 0 {
		return "", false
	}
	sort.Slice(cands, func(i, j int) bool {
		if cands[i].major != cands[j].major {
			return cands[i].major > cands[j].major
		}
		if cands[i].minor != cands[j].minor {
			return cands[i].minor > cands[j].minor
		}
		return cands[i].patch > cands[j].patch
	})
	return cands[0].skillFile, true
}

func parseSemver(s string) (int, int, int, bool) {
	m := semverRe.FindStringSubmatch(s)
	if len(m) != 4 {
		return 0, 0, 0, false
	}
	maj, _ := strconv.Atoi(m[1])
	min, _ := strconv.Atoi(m[2])
	pat, _ := strconv.Atoi(m[3])
	return maj, min, pat, true
}

func loadSkillFile(dirPath, skillFile, dirName string, scope Scope, source, pluginID string, versioned bool) Skill {
	rawBytes, err := os.ReadFile(skillFile)
	content := string(rawBytes)
	size := int64(len(rawBytes))

	s := Skill{
		Name:       dirName,
		DirName:    dirName,
		Scope:      scope,
		Source:     source,
		Path:       dirPath,
		File:       skillFile,
		Plugin:     pluginID,
		Versioned:  versioned,
		Enabled:    true,
		BodyTokens: EstimateTokens(content),
		BodyBytes:  size,
		Lines:      countLines(content),
		SizeBytes:  size,
	}
	if err != nil {
		s.FrontmatterErr = err.Error()
		return s
	}

	fm, body, hasFM, fmErr := ParseFrontmatter(content)
	if fmErr != nil {
		s.FrontmatterErr = fmErr.Error()
	} else if !hasFM {
		s.FrontmatterErr = "missing YAML frontmatter"
	} else {
		s.BodyBytes = int64(len(body))
	}
	if fm.Name != "" {
		s.Name = fm.Name
	}
	s.Description = fm.Description
	s.DisableModelInvocation = fm.DisableModelInvocation
	s.DisableSlashCommand = fm.DisableSlashCommand
	if !s.DisableModelInvocation && s.Description != "" {
		s.IdleTokens = EstimateTokens(s.Name + " " + s.File + " " + s.Description)
	}
	return s
}

func loadStandaloneRule(rulePath string, scope Scope, source, homeDir string, seenPaths map[string]bool) (Rule, bool) {
	if !isFileFollowingSymlink(rulePath) {
		return Rule{}, false
	}
	realP := evalOrClean(rulePath)
	if seenPaths[realP] {
		return Rule{}, false
	}
	seenPaths[realP] = true
	return parseRuleFile(rulePath, scope, source, "", false, true, homeDir), true
}

func discoverModularRules(dirs []string, scope Scope, source, homeDir string, globalExclude []string, seenPaths map[string]bool) []Rule {
	var out []Rule
	for _, base := range dirs {
		entries, err := os.ReadDir(base)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if strings.HasPrefix(entry.Name(), ".") || !strings.HasSuffix(entry.Name(), ".md") {
				continue
			}
			itemPath := filepath.Join(base, entry.Name())
			if !isFileFollowingSymlink(itemPath) {
				continue
			}
			if isExcludedByGlobal(entry.Name(), entry.Name(), itemPath, true, globalExclude) {
				continue
			}
			realP := evalOrClean(itemPath)
			if seenPaths[realP] {
				continue
			}
			seenPaths[realP] = true
			out = append(out, parseRuleFile(itemPath, scope, source, "", true, false, homeDir))
		}
	}
	return out
}

func discoverRulesFromManifest(cm collectedManifests, scope Scope, wsRoot, homeDir string, seenPaths map[string]bool) []Rule {
	var out []Rule
	for _, tgt := range cm.targets {
		inWorkspace := wsRoot != "" && isSubpath(tgt.baseDir, wsRoot)
		if (scope == ScopeWorkspace && !inWorkspace) || (scope == ScopeGlobal && inWorkspace) {
			continue
		}
		if isFileFollowingSymlink(tgt.baseDir) && strings.HasSuffix(tgt.baseDir, ".md") {
			name := filepath.Base(tgt.baseDir)
			if !isIncludedByTarget(tgt, name, name, tgt.baseDir, true, cm.globalExclude) {
				continue
			}
			realP := evalOrClean(tgt.baseDir)
			if seenPaths[realP] {
				continue
			}
			seenPaths[realP] = true
			out = append(out, parseRuleFile(tgt.baseDir, scope, "manifest", "", true, false, homeDir))
			continue
		}
		entries, err := os.ReadDir(tgt.baseDir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if strings.HasPrefix(entry.Name(), ".") || !strings.HasSuffix(entry.Name(), ".md") {
				continue
			}
			itemPath := filepath.Join(tgt.baseDir, entry.Name())
			if !isFileFollowingSymlink(itemPath) {
				continue
			}
			if !isIncludedByTarget(tgt, entry.Name(), entry.Name(), itemPath, true, cm.globalExclude) {
				continue
			}
			realP := evalOrClean(itemPath)
			if seenPaths[realP] {
				continue
			}
			seenPaths[realP] = true
			out = append(out, parseRuleFile(itemPath, scope, "manifest", "", true, false, homeDir))
		}
	}
	return out
}

func parseRuleFile(rulePath string, scope Scope, source, pluginID string, isModular, isStandalone bool, homeDir string) Rule {
	name := filepath.Base(rulePath)
	rawBytes, err := os.ReadFile(rulePath)
	content := string(rawBytes)
	r := Rule{
		Name:         name,
		Title:        strings.TrimSuffix(name, ".md"),
		Scope:        scope,
		Source:       source,
		Plugin:       pluginID,
		IsModular:    isModular,
		IsStandalone: isStandalone,
		Path:         rulePath,
		Enabled:      true,
		SizeBytes:    int64(len(rawBytes)),
	}
	if err != nil {
		r.FrontmatterErr = err.Error()
		return r
	}

	fm, body, hasFM, fmErr := ParseFrontmatter(content)
	if fmErr != nil {
		if isModular {
			r.FrontmatterErr = fmErr.Error()
		}
	} else if isModular && !hasFM {
		r.FrontmatterErr = "missing YAML frontmatter (rule silently discarded by Antigravity)"
	}

	if fm.Name != "" {
		r.Title = fm.Name
	}
	r.Description = fm.Description
	r.Globs = fm.Globs
	r.Trigger = fm.Trigger
	if (isStandalone || pluginID != "") && r.Trigger == "" {
		r.Trigger = "always_on"
	}

	expanded, incErr := expandRuleIncludes(rulePath, body, homeDir, map[string]bool{evalOrClean(rulePath): true})
	if incErr != "" {
		r.IncludeErr = incErr
	}
	r.ExpandedBytes = int64(len(expanded))

	switch r.Trigger {
	case "manual":
		r.IdleTokens = 0
	case "model_decision", "glob":
		r.IdleTokens = EstimateTokens(r.Path + ": " + r.Description)
	default:
		capped := expanded
		if len(capped) > maxRuleBytesCap {
			capped = capped[:maxRuleBytesCap]
		}
		r.IdleTokens = EstimateTokens(capped)
	}
	return r
}

func expandRuleIncludes(rulePath, body, homeDir string, visited map[string]bool) (string, string) {
	baseDir := filepath.Dir(rulePath)
	masked := fencedCodeBlock.ReplaceAllStringFunc(body, func(m string) string {
		return strings.Repeat(" ", len(m))
	})
	matches := atIncludeRe.FindAllStringSubmatchIndex(masked, -1)
	if len(matches) == 0 {
		return body, ""
	}

	var b strings.Builder
	var firstErr string
	last := 0
	for _, idx := range matches {
		b.WriteString(body[last:idx[0]])
		rawTarget := strings.TrimSpace(body[idx[2]:idx[3]])
		targetPath := resolveIncludePath(rawTarget, baseDir, homeDir)
		realTarget := evalOrClean(targetPath)

		if visited[realTarget] {
			b.WriteString(body[idx[0]:idx[1]])
			last = idx[1]
			continue
		}
		incBytes, err := os.ReadFile(targetPath)
		if err != nil {
			if firstErr == "" {
				firstErr = fmt.Sprintf("broken @include %q", rawTarget)
			}
			b.WriteString(body[idx[0]:idx[1]])
			last = idx[1]
			continue
		}

		_, incBody, hasFM, fmErr := ParseFrontmatter(string(incBytes))
		textToSplice := string(incBytes)
		if hasFM && fmErr == nil {
			textToSplice = incBody
		}
		visited[realTarget] = true
		expandedChild, childErr := expandRuleIncludes(targetPath, textToSplice, homeDir, visited)
		delete(visited, realTarget)
		if firstErr == "" && childErr != "" {
			firstErr = childErr
		}
		b.WriteString(expandedChild)
		last = idx[1]
	}
	b.WriteString(body[last:])
	return b.String(), firstErr
}

func resolveIncludePath(rawTarget, baseDir, homeDir string) string {
	if rawTarget == "~" {
		return homeDir
	}
	if strings.HasPrefix(rawTarget, "~/") {
		return filepath.Join(homeDir, filepath.FromSlash(rawTarget[2:]))
	}
	if filepath.IsAbs(rawTarget) {
		return filepath.Clean(rawTarget)
	}
	return filepath.Clean(filepath.Join(baseDir, filepath.FromSlash(rawTarget)))
}

func discoverSubagentDirs(dirs []string, scope Scope, pluginID string, globalExclude []string, seenNames, seenPaths map[string]bool) []Subagent {
	var out []Subagent
	for _, base := range dirs {
		entries, err := os.ReadDir(base)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if strings.HasPrefix(entry.Name(), ".") {
				continue
			}
			var itemPath string
			var relName string
			if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".md") {
				itemPath = filepath.Join(base, entry.Name())
				relName = entry.Name()
			} else if isDirFollowingSymlink(filepath.Join(base, entry.Name())) {
				cand := filepath.Join(base, entry.Name(), "agent.md")
				if !isFileFollowingSymlink(cand) {
					continue
				}
				itemPath = cand
				relName = entry.Name()
			} else {
				continue
			}
			if isExcludedByGlobal(relName, relName, itemPath, true, globalExclude) {
				continue
			}
			realP := evalOrClean(itemPath)
			if seenPaths[realP] {
				continue
			}
			seenPaths[realP] = true

			a := parseSubagentFile(itemPath, relName, scope, pluginID)
			if seenNames != nil {
				if seenNames[a.Name] {
					continue
				}
				seenNames[a.Name] = true
			}
			out = append(out, a)
		}
	}
	return out
}

func discoverSubagentsFromManifest(cm collectedManifests, scope Scope, wsRoot string, seenNames, seenPaths map[string]bool) []Subagent {
	var out []Subagent
	for _, tgt := range cm.targets {
		inWorkspace := wsRoot != "" && isSubpath(tgt.baseDir, wsRoot)
		if (scope == ScopeWorkspace && !inWorkspace) || (scope == ScopeGlobal && inWorkspace) {
			continue
		}
		if isFileFollowingSymlink(tgt.baseDir) && strings.HasSuffix(tgt.baseDir, ".md") {
			name := filepath.Base(tgt.baseDir)
			if !isIncludedByTarget(tgt, name, name, tgt.baseDir, true, cm.globalExclude) {
				continue
			}
			realP := evalOrClean(tgt.baseDir)
			if seenPaths[realP] {
				continue
			}
			seenPaths[realP] = true
			a := parseSubagentFile(tgt.baseDir, name, scope, "")
			if seenNames != nil {
				if seenNames[a.Name] {
					continue
				}
				seenNames[a.Name] = true
			}
			out = append(out, a)
			continue
		}
		for _, a := range discoverSubagentDirs([]string{tgt.baseDir}, scope, "", cm.globalExclude, seenNames, seenPaths) {
			out = append(out, a)
		}
	}
	return out
}

func parseSubagentFile(itemPath, fallbackName string, scope Scope, pluginID string) Subagent {
	rawBytes, err := os.ReadFile(itemPath)
	content := string(rawBytes)
	name := strings.TrimSuffix(fallbackName, ".md")
	a := Subagent{
		Name:    name,
		Scope:   scope,
		Plugin:  pluginID,
		Path:    itemPath,
		Enabled: true,
	}
	if err != nil {
		a.FrontmatterErr = err.Error()
		return a
	}

	fm, _, _, fmErr := ParseFrontmatter(content)
	if fmErr != nil {
		a.FrontmatterErr = fmErr.Error()
	}
	if fm.Name != "" {
		a.Name = fm.Name
	}
	a.Description = fm.Description
	a.Model = fm.Model
	if a.Description != "" {
		a.IdleTokens = EstimateTokens(a.Name + " " + a.Path + " " + a.Description)
	} else {
		a.IdleTokens = EstimateTokens(content)
	}
	return a
}

func discoverPluginsInDir(pluginsDir string, scope Scope, homeDir string, cfg map[string]any, globalExclude []string, seenPaths map[string]bool) []Plugin {
	entries, err := os.ReadDir(pluginsDir)
	if err != nil {
		return nil
	}

	var out []Plugin
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		pDir := filepath.Join(pluginsDir, entry.Name())
		if !isDirFollowingSymlink(pDir) {
			continue
		}
		if isExcludedByGlobal(entry.Name(), entry.Name(), pDir, false, globalExclude) {
			continue
		}
		if p, ok := loadPluginDir(pDir, entry.Name(), scope, homeDir, cfg, seenPaths); ok {
			out = append(out, p)
		}
	}
	return out
}

func discoverPluginsFromManifest(cm collectedManifests, wsRoot, homeDir string, wsCfg, glCfg map[string]any, seenPaths map[string]bool) []Plugin {
	var out []Plugin
	for _, tgt := range cm.targets {
		inWorkspace := wsRoot != "" && isSubpath(tgt.baseDir, wsRoot)
		scope := ScopeGlobal
		cfg := glCfg
		if inWorkspace {
			scope = ScopeWorkspace
			cfg = wsCfg
		}

		if findPluginManifest(tgt.baseDir) != "" || isDirFollowingSymlink(filepath.Join(tgt.baseDir, "skills")) {
			name := filepath.Base(tgt.baseDir)
			if !isIncludedByTarget(tgt, name, name, tgt.baseDir, false, cm.globalExclude) {
				continue
			}
			if p, ok := loadPluginDir(tgt.baseDir, name, scope, homeDir, cfg, seenPaths); ok {
				out = append(out, p)
			}
			continue
		}

		entries, err := os.ReadDir(tgt.baseDir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if strings.HasPrefix(entry.Name(), ".") {
				continue
			}
			pDir := filepath.Join(tgt.baseDir, entry.Name())
			if !isDirFollowingSymlink(pDir) {
				continue
			}
			if !isIncludedByTarget(tgt, entry.Name(), entry.Name(), pDir, false, cm.globalExclude) {
				continue
			}
			if p, ok := loadPluginDir(pDir, entry.Name(), scope, homeDir, cfg, seenPaths); ok {
				out = append(out, p)
			}
		}
	}
	return out
}

func loadPluginDir(pDir, dirID string, scope Scope, homeDir string, cfg map[string]any, seenPaths map[string]bool) (Plugin, bool) {
	realP := evalOrClean(pDir)
	if seenPaths[realP] {
		return Plugin{}, false
	}

	manifestPath := findPluginManifest(pDir)
	hasSkillsDir := isDirFollowingSymlink(filepath.Join(pDir, "skills"))
	if manifestPath == "" && !hasSkillsDir {
		return Plugin{}, false
	}
	seenPaths[realP] = true

	p := Plugin{
		ID:           dirID,
		ManifestName: dirID,
		DisplayName:  dirID,
		Scope:        scope,
		Path:         pDir,
		HasHooks:     isFileFollowingSymlink(filepath.Join(pDir, "hooks.json")),
	}

	skillDirs := []string{filepath.Join(pDir, "skills")}
	if manifestPath != "" {
		raw, err := os.ReadFile(manifestPath)
		if err != nil {
			p.ManifestErr = err.Error()
		} else {
			var m pluginManifest
			if err := json.Unmarshal(config.StripJSONC(raw), &m); err != nil {
				p.ManifestErr = fmt.Sprintf("invalid plugin manifest: %v", err)
			} else {
				if strings.TrimSpace(m.Name) != "" {
					p.ManifestName = strings.TrimSpace(m.Name)
				}
				if strings.TrimSpace(m.DisplayName) != "" {
					p.DisplayName = strings.TrimSpace(m.DisplayName)
				} else if p.ManifestName != "" {
					p.DisplayName = p.ManifestName
				}
				p.Version = m.Version
				p.Description = m.Description
				p.DefaultDisabled = m.Disabled
				if custom := extractSkillRoots(pDir, m.Skills); len(custom) > 0 {
					skillDirs = custom
				}
			}
		}
	}

	if explicit, ok := config.HasExplicitEnabled(cfg, config.SectionPlugins, dirID); ok {
		p.Enabled = explicit
	} else {
		p.Enabled = !p.DefaultDisabled
	}

	seenSkillPaths := map[string]bool{}
	seenSkillNames := map[string]bool{}
	for _, root := range skillDirs {
		directSkill := filepath.Join(root, "SKILL.md")
		if isFileFollowingSymlink(directSkill) {
			realRoot := evalOrClean(root)
			if !seenSkillPaths[realRoot] {
				seenSkillPaths[realRoot] = true
				sk := loadSkillFile(root, directSkill, filepath.Base(root), scope, "plugin:"+p.ID, p.ID, false)
				sk.Enabled = p.Enabled && config.IsEnabled(cfg, config.SectionSkills, sk.Name)
				if !seenSkillNames[sk.Name] {
					seenSkillNames[sk.Name] = true
					p.Skills = append(p.Skills, sk)
				}
			}
		}
		for _, sk := range discoverSkillDirs([]string{root}, scope, "plugin:"+p.ID, p.ID, nil, seenSkillNames, seenSkillPaths) {
			sk.Enabled = p.Enabled && config.IsEnabled(cfg, config.SectionSkills, sk.Name)
			p.Skills = append(p.Skills, sk)
		}
	}

	p.Rules = discoverPluginRules(filepath.Join(pDir, "rules"), scope, p.ID, p.Enabled, homeDir)
	p.RuleCount = len(p.Rules)

	p.Subagents = discoverSubagentDirs([]string{filepath.Join(pDir, "agents")}, scope, p.ID, nil, map[string]bool{}, map[string]bool{})
	for i := range p.Subagents {
		p.Subagents[i].Enabled = p.Enabled
	}
	p.AgentCount = len(p.Subagents)

	mcpPath := filepath.Join(pDir, "mcp_config.json")
	if rawMCP, err := os.ReadFile(mcpPath); err == nil {
		var mc mcpConfigFile
		if json.Unmarshal(config.StripJSONC(rawMCP), &mc) == nil && len(mc.MCPServers) > 0 {
			for k := range mc.MCPServers {
				p.MCPServers = append(p.MCPServers, k)
			}
			sort.Strings(p.MCPServers)
		}
	}

	for _, sk := range p.Skills {
		if sk.Enabled {
			p.IdleTokens += sk.IdleTokens
		}
	}
	for _, a := range p.Subagents {
		if a.Enabled {
			p.IdleTokens += a.IdleTokens
		}
	}

	return p, true
}

func discoverPluginRules(rulesDir string, scope Scope, pluginID string, pluginEnabled bool, homeDir string) []Rule {
	entries, err := os.ReadDir(rulesDir)
	if err != nil {
		return nil
	}
	var out []Rule
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".") || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}
		itemPath := filepath.Join(rulesDir, entry.Name())
		if !isFileFollowingSymlink(itemPath) {
			continue
		}
		r := parseRuleFile(itemPath, scope, "plugin:"+pluginID, pluginID, false, false, homeDir)
		r.Enabled = pluginEnabled
		out = append(out, r)
	}
	return out
}

func findPluginManifest(pDir string) string {
	for _, rel := range []string{
		"plugin.json",
		filepath.Join(".antigravity-plugin", "plugin.json"),
		filepath.Join(".gemini-plugin", "plugin.json"),
	} {
		cand := filepath.Join(pDir, rel)
		if isFileFollowingSymlink(cand) {
			return cand
		}
	}
	return ""
}

func extractSkillRoots(pluginDir string, raw any) []string {
	var rels []string
	switch v := raw.(type) {
	case string:
		if strings.TrimSpace(v) != "" {
			rels = append(rels, v)
		}
	case []any:
		for _, item := range v {
			if s, ok := item.(string); ok && strings.TrimSpace(s) != "" {
				rels = append(rels, s)
			}
		}
	}

	var roots []string
	for _, rel := range rels {
		cleaned := filepath.Clean(filepath.Join(pluginDir, rel))
		if isSubpath(cleaned, pluginDir) {
			roots = append(roots, cleaned)
		}
	}
	return roots
}

func isSubpath(path, root string) bool {
	if path == "" || root == "" {
		return false
	}
	p := evalOrClean(path)
	r := evalOrClean(root)
	if p == r {
		return true
	}
	return strings.HasPrefix(p, r+string(filepath.Separator))
}

func resolvePath(p string) string {
	if p == "" {
		return ""
	}
	abs, err := filepath.Abs(p)
	if err != nil {
		return filepath.Clean(p)
	}
	if real, err := filepath.EvalSymlinks(abs); err == nil {
		return real
	}
	return abs
}

func evalOrClean(p string) string {
	if real, err := filepath.EvalSymlinks(p); err == nil {
		return real
	}
	return filepath.Clean(p)
}

func exists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

func isDirFollowingSymlink(p string) bool {
	info, err := os.Stat(p)
	return err == nil && info.IsDir()
}

func isFileFollowingSymlink(p string) bool {
	info, err := os.Stat(p)
	return err == nil && !info.IsDir()
}
