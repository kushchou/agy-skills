package discover

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/kush-chou/agy-skills/internal/config"
)

type pluginManifest struct {
	Name        string `json:"name"`
	DisplayName string `json:"displayName"`
	Version     string `json:"version"`
	Description string `json:"description"`
	Skills      any    `json:"skills"`
}

// FindWorkspaceRoot walks upward from startDir looking for .git, .agents, or .gemini.
// It never returns homeDir itself.
func FindWorkspaceRoot(startDir, homeDir string) string {
	curr := resolvePath(startDir)
	home := resolvePath(homeDir)
	if curr == "" || curr == home {
		return ""
	}

	for {
		if curr == home {
			return ""
		}
		for _, marker := range []string{".git", ".agents", ".gemini"} {
			if exists(filepath.Join(curr, marker)) {
				return curr
			}
		}
		parent := filepath.Dir(curr)
		if parent == curr {
			return ""
		}
		curr = parent
	}
}

// Discover performs strictly read-only discovery across workspace and global scopes.
func Discover(workspaceRoot, homeDir string) (*Registry, error) {
	home := resolvePath(homeDir)
	if home == "" {
		h, err := os.UserHomeDir()
		if err != nil {
			return nil, err
		}
		home = resolvePath(h)
	}

	var wsRoot string
	if workspaceRoot != "" {
		resolved := resolvePath(workspaceRoot)
		if resolved != home {
			wsRoot = resolved
		}
	} else if cwd, err := os.Getwd(); err == nil {
		wsRoot = FindWorkspaceRoot(cwd, home)
	}

	globalCfgDir := filepath.Join(home, ".gemini", "config")
	reg := &Registry{
		WorkspaceRoot:   wsRoot,
		HomeDir:         home,
		GlobalConfigDir: globalCfgDir,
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

	var wsSkills, glSkills []Skill
	if wsRoot != "" {
		wsSkills = discoverSkillsInDirs([]string{
			filepath.Join(wsRoot, ".agents", "skills"),
			filepath.Join(wsRoot, ".gemini", "skills"),
		}, ScopeWorkspace, "")
		for i := range wsSkills {
			wsSkills[i].Enabled = config.IsEnabled(wsCfg, config.SectionSkills, wsSkills[i].Name)
		}
	}

	glSkills = discoverSkillsInDirs([]string{
		filepath.Join(globalCfgDir, "skills"),
	}, ScopeGlobal, "")
	wsSkillNames := make(map[string]bool, len(wsSkills))
	for _, s := range wsSkills {
		wsSkillNames[s.Name] = true
	}
	for i := range glSkills {
		if wsSkillNames[glSkills[i].Name] {
			glSkills[i].Overridden = true
			glSkills[i].Enabled = false
		} else {
			glSkills[i].Enabled = config.IsEnabled(glCfg, config.SectionSkills, glSkills[i].Name)
		}
	}
	reg.Skills = append(wsSkills, glSkills...)

	var wsRules, glRules []Rule
	if wsRoot != "" {
		wsRules = discoverRulesInDirs([]string{
			filepath.Join(wsRoot, ".agents", "rules"),
			filepath.Join(wsRoot, ".gemini", "rules"),
		}, ScopeWorkspace)
		for i := range wsRules {
			wsRules[i].Enabled = config.IsEnabled(wsCfg, config.SectionRules, wsRules[i].Name)
		}
	}
	glRules = discoverRulesInDirs([]string{
		filepath.Join(globalCfgDir, "rules"),
	}, ScopeGlobal)
	wsRuleNames := make(map[string]bool, len(wsRules))
	for _, r := range wsRules {
		wsRuleNames[r.Name] = true
	}
	for i := range glRules {
		if wsRuleNames[glRules[i].Name] {
			glRules[i].Overridden = true
			glRules[i].Enabled = false
		} else {
			glRules[i].Enabled = config.IsEnabled(glCfg, config.SectionRules, glRules[i].Name)
		}
	}
	reg.Rules = append(wsRules, glRules...)

	var wsSubagents, glSubagents []Subagent
	if wsRoot != "" {
		wsSubagents = discoverSubagentsInDirs([]string{
			filepath.Join(wsRoot, ".agents", "agents"),
			filepath.Join(wsRoot, ".gemini", "agents"),
		}, ScopeWorkspace)
		for i := range wsSubagents {
			wsSubagents[i].Enabled = config.IsEnabled(wsCfg, config.SectionSubagents, wsSubagents[i].Name)
		}
	}
	glSubagents = discoverSubagentsInDirs([]string{
		filepath.Join(globalCfgDir, "agents"),
	}, ScopeGlobal)
	wsAgentNames := make(map[string]bool, len(wsSubagents))
	for _, a := range wsSubagents {
		wsAgentNames[a.Name] = true
	}
	for i := range glSubagents {
		if wsAgentNames[glSubagents[i].Name] {
			glSubagents[i].Overridden = true
			glSubagents[i].Enabled = false
		} else {
			glSubagents[i].Enabled = config.IsEnabled(glCfg, config.SectionSubagents, glSubagents[i].Name)
		}
	}
	reg.Subagents = append(wsSubagents, glSubagents...)

	reg.Plugins = discoverPlugins(filepath.Join(globalCfgDir, "plugins"), glCfg)
	return reg, nil
}

// SetEnabled updates enabled state in the appropriate config.json atomically.
func (r *Registry) SetEnabled(kind, name, scope string, enabled bool) (string, error) {
	targetKind, targetName, targetScope, cfgPath, err := r.resolveTarget(kind, name, scope, false)
	if err != nil {
		return "", err
	}

	cfg, err := config.Read(cfgPath)
	if err != nil {
		return "", err
	}
	section := sectionForKind(targetKind)
	config.SetEnabled(cfg, section, targetName, enabled)
	if err := config.WriteAtomic(cfgPath, cfg); err != nil {
		return "", err
	}

	return fmt.Sprintf("%s %q (%s)", targetKind, targetName, targetScope), nil
}

// Remove deletes the item from disk and removes its key from config.json.
func (r *Registry) Remove(kind, name, scope string) (string, error) {
	targetKind, targetName, targetScope, cfgPath, targetPath, pluginOwner, err := r.resolveRemovalTarget(kind, name, scope)
	if err != nil {
		return "", err
	}
	if pluginOwner != "" {
		return "", fmt.Errorf("skill %q belongs to plugin %q; remove the plugin instead", targetName, pluginOwner)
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

func (r *Registry) resolveTarget(kind, name, scope string, allowPluginSkill bool) (Kind, string, Scope, string, error) {
	k, n, s, cfgPath, _, _, err := r.lookup(kind, name, scope, allowPluginSkill)
	return k, n, s, cfgPath, err
}

func (r *Registry) resolveRemovalTarget(kind, name, scope string) (Kind, string, Scope, string, string, string, error) {
	return r.lookup(kind, name, scope, true)
}

func (r *Registry) lookup(kind, name, scope string, allowPluginSkill bool) (Kind, string, Scope, string, string, string, error) {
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
		if allowPluginSkill || wantKind == KindSkill {
			for _, p := range r.Plugins {
				for _, s := range p.Skills {
					if matchScope(s.Scope) && (s.Name == name || s.DirName == name) {
						return KindSkill, s.Name, ScopeGlobal, config.GlobalPath(r.HomeDir), s.Path, p.ID, nil
					}
				}
			}
		}
	}

	if wantKind == "" || wantKind == KindPlugin {
		for _, p := range r.Plugins {
			if matchScope(ScopeGlobal) && p.ID == name {
				return KindPlugin, p.ID, ScopeGlobal, config.GlobalPath(r.HomeDir), p.Path, "", nil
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

func discoverSkillsInDirs(dirs []string, scope Scope, pluginID string) []Skill {
	seenNames := map[string]bool{}
	seenPaths := map[string]bool{}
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
			realPath := evalOrClean(itemPath)
			if seenPaths[realPath] {
				continue
			}
			skillFile := filepath.Join(itemPath, "SKILL.md")
			if !isFileFollowingSymlink(skillFile) {
				continue
			}
			seenPaths[realPath] = true

			skill := loadSkillFile(itemPath, skillFile, entry.Name(), scope, pluginID)
			if seenNames[skill.Name] {
				continue
			}
			seenNames[skill.Name] = true
			out = append(out, skill)
		}
	}
	return out
}

func loadSkillFile(dirPath, skillFile, dirName string, scope Scope, pluginID string) Skill {
	rawBytes, err := os.ReadFile(skillFile)
	content := string(rawBytes)
	size := int64(len(rawBytes))

	s := Skill{
		Name:       dirName,
		DirName:    dirName,
		Scope:      scope,
		Path:       dirPath,
		File:       skillFile,
		Plugin:     pluginID,
		Enabled:    true,
		BodyTokens: EstimateTokens(content),
		Lines:      countLines(content),
		SizeBytes:  size,
	}
	if err != nil {
		s.FrontmatterErr = err.Error()
		return s
	}

	fm, _, hasFM, fmErr := ParseFrontmatter(content)
	if fmErr != nil {
		s.FrontmatterErr = fmErr.Error()
	} else if !hasFM {
		s.FrontmatterErr = "missing YAML frontmatter"
	}
	if fm.Name != "" {
		s.Name = fm.Name
	}
	s.Description = fm.Description
	s.DisableModelInvocation = fm.DisableModelInvocation
	if !s.DisableModelInvocation && s.Description != "" {
		s.IdleTokens = EstimateTokens(s.Name + ": " + s.Description)
	}
	return s
}

func discoverRulesInDirs(dirs []string, scope Scope) []Rule {
	seenNames := map[string]bool{}
	seenPaths := map[string]bool{}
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
			realPath := evalOrClean(itemPath)
			if seenPaths[realPath] || seenNames[entry.Name()] {
				continue
			}
			seenPaths[realPath] = true
			seenNames[entry.Name()] = true

			rawBytes, err := os.ReadFile(itemPath)
			content := string(rawBytes)
			r := Rule{
				Name:      entry.Name(),
				Title:     strings.TrimSuffix(entry.Name(), ".md"),
				Scope:     scope,
				Path:      itemPath,
				Enabled:   true,
				SizeBytes: int64(len(rawBytes)),
			}
			if err != nil {
				r.FrontmatterErr = err.Error()
				out = append(out, r)
				continue
			}

			fm, _, _, fmErr := ParseFrontmatter(content)
			if fmErr != nil {
				r.FrontmatterErr = fmErr.Error()
			}
			if fm.Name != "" {
				r.Title = fm.Name
			}
			r.Description = fm.Description
			r.Trigger = fm.Trigger
			if r.Trigger == "model_decision" {
				r.IdleTokens = EstimateTokens(r.Title + ": " + r.Description)
			} else {
				r.IdleTokens = EstimateTokens(content)
			}
			out = append(out, r)
		}
	}
	return out
}

func discoverSubagentsInDirs(dirs []string, scope Scope) []Subagent {
	seenNames := map[string]bool{}
	seenPaths := map[string]bool{}
	var out []Subagent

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
			realPath := evalOrClean(itemPath)
			if seenPaths[realPath] {
				continue
			}
			seenPaths[realPath] = true

			rawBytes, err := os.ReadFile(itemPath)
			content := string(rawBytes)
			name := strings.TrimSuffix(entry.Name(), ".md")
			a := Subagent{
				Name:    name,
				Scope:   scope,
				Path:    itemPath,
				Enabled: true,
			}
			if err != nil {
				a.FrontmatterErr = err.Error()
			} else {
				fm, _, _, fmErr := ParseFrontmatter(content)
				if fmErr != nil {
					a.FrontmatterErr = fmErr.Error()
				}
				if fm.Name != "" {
					a.Name = fm.Name
				}
				a.Description = fm.Description
				if a.Description != "" {
					a.IdleTokens = EstimateTokens(a.Name + ": " + a.Description)
				} else {
					a.IdleTokens = EstimateTokens(content)
				}
			}
			if seenNames[a.Name] {
				continue
			}
			seenNames[a.Name] = true
			out = append(out, a)
		}
	}
	return out
}

func discoverPlugins(pluginsDir string, glCfg map[string]any) []Plugin {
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

		manifestPath := filepath.Join(pDir, "plugin.json")
		hasManifest := isFileFollowingSymlink(manifestPath)
		hasSkillsDir := isDirFollowingSymlink(filepath.Join(pDir, "skills"))
		if !hasManifest && !hasSkillsDir {
			continue
		}

		p := Plugin{
			ID:          entry.Name(),
			DisplayName: entry.Name(),
			Path:        pDir,
			Enabled:     config.IsEnabled(glCfg, config.SectionPlugins, entry.Name()),
		}

		skillDirs := []string{filepath.Join(pDir, "skills")}
		if hasManifest {
			if raw, err := os.ReadFile(manifestPath); err == nil {
				var m pluginManifest
				if json.Unmarshal(raw, &m) == nil {
					if m.DisplayName != "" {
						p.DisplayName = m.DisplayName
					} else if m.Name != "" {
						p.DisplayName = m.Name
					}
					p.Version = m.Version
					p.Description = m.Description
					if custom := extractSkillRoots(pDir, m.Skills); len(custom) > 0 {
						skillDirs = custom
					}
				}
			}
		}

		seenPaths := map[string]bool{}
		seenNames := map[string]bool{}
		for _, root := range skillDirs {
			// Support direct SKILL.md inside skills root (e.g. android-cli-plugin/skills/SKILL.md).
			directSkill := filepath.Join(root, "SKILL.md")
			if isFileFollowingSymlink(directSkill) {
				realRoot := evalOrClean(root)
				if !seenPaths[realRoot] {
					seenPaths[realRoot] = true
					sk := loadSkillFile(root, directSkill, filepath.Base(root), ScopeGlobal, p.ID)
					sk.Enabled = p.Enabled && config.IsEnabled(glCfg, config.SectionSkills, sk.Name)
					if !seenNames[sk.Name] {
						seenNames[sk.Name] = true
						p.Skills = append(p.Skills, sk)
					}
				}
			}

			for _, sk := range discoverSkillsInDirs([]string{root}, ScopeGlobal, p.ID) {
				realP := evalOrClean(sk.Path)
				if seenPaths[realP] || seenNames[sk.Name] {
					continue
				}
				seenPaths[realP] = true
				seenNames[sk.Name] = true
				sk.Enabled = p.Enabled && config.IsEnabled(glCfg, config.SectionSkills, sk.Name)
				p.Skills = append(p.Skills, sk)
			}
		}

		for _, sk := range p.Skills {
			if sk.Enabled {
				p.IdleTokens += sk.IdleTokens
			}
		}
		out = append(out, p)
	}
	return out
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
		if strings.HasPrefix(cleaned, pluginDir) {
			roots = append(roots, cleaned)
		}
	}
	return roots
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
