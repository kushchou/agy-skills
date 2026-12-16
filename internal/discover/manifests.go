package discover

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/kush-chou/agy-skills/internal/config"
)

type manifestFile struct {
	Inherits []manifestRef   `json:"inherits"`
	Entries  []manifestEntry `json:"entries"`
	Exclude  []string        `json:"exclude"`
}

type manifestRef struct {
	Path        string   `json:"path"`
	IncludeOnly []string `json:"include_only"`
	Exclude     []string `json:"exclude"`
}

type manifestEntry struct {
	Path        string   `json:"path"`
	IncludeOnly []string `json:"include_only"`
	Exclude     []string `json:"exclude"`
}

type manifestTarget struct {
	baseDir     string
	includeOnly []string
	exclude     []string
}

type collectedManifests struct {
	targets       []manifestTarget
	globalExclude []string
}

func loadManifestSet(manifestPaths []string, wsRoot, homeDir string) collectedManifests {
	var out collectedManifests
	visited := map[string]bool{}
	for _, mp := range manifestPaths {
		loadManifestRecursive(mp, wsRoot, homeDir, nil, nil, visited, &out)
	}
	return out
}

func loadManifestRecursive(
	manifestPath, wsRoot, homeDir string,
	inheritedIncludeOnly, inheritedExclude []string,
	visited map[string]bool,
	out *collectedManifests,
) {
	realPath := evalOrClean(manifestPath)
	if visited[realPath] || !isFileFollowingSymlink(manifestPath) {
		return
	}
	visited[realPath] = true

	raw, err := os.ReadFile(manifestPath)
	if err != nil {
		return
	}
	var mf manifestFile
	if err := json.Unmarshal(config.StripJSONC(raw), &mf); err != nil {
		return
	}

	out.globalExclude = append(out.globalExclude, mf.Exclude...)

	// Relative paths resolve from the folder containing the .agents/ dot-dir,
	// or from ~/.gemini/config/ for global manifests.
	dotDir := filepath.Dir(manifestPath)
	anchorDir := dotDir
	baseName := filepath.Base(dotDir)
	if baseName == ".agents" || baseName == ".agent" || baseName == "_agents" || baseName == "_agent" {
		anchorDir = filepath.Dir(dotDir)
	}

	for _, inh := range mf.Inherits {
		childPath := resolveManifestPath(inh.Path, anchorDir, wsRoot, homeDir)
		if childPath == "" {
			continue
		}
		inc := mergeSlices(inheritedIncludeOnly, inh.IncludeOnly)
		exc := mergeSlices(inheritedExclude, inh.Exclude)
		loadManifestRecursive(childPath, wsRoot, homeDir, inc, exc, visited, out)
	}

	for _, ent := range mf.Entries {
		targetPath := resolveManifestPath(ent.Path, anchorDir, wsRoot, homeDir)
		if targetPath == "" {
			continue
		}
		out.targets = append(out.targets, manifestTarget{
			baseDir:     targetPath,
			includeOnly: mergeSlices(inheritedIncludeOnly, ent.IncludeOnly),
			exclude:     mergeSlices(inheritedExclude, ent.Exclude),
		})
	}
}

func resolveManifestPath(raw, anchorDir, wsRoot, homeDir string) string {
	p := strings.TrimSpace(raw)
	if p == "" {
		return ""
	}
	if p == "~" {
		return homeDir
	}
	if strings.HasPrefix(p, "~/") || strings.HasPrefix(p, `~\`) {
		return filepath.Join(homeDir, filepath.FromSlash(strings.ReplaceAll(p[2:], `\`, "/")))
	}
	if filepath.IsAbs(p) {
		return filepath.Clean(p)
	}
	cand := filepath.Join(anchorDir, filepath.FromSlash(p))
	if exists(cand) || wsRoot == "" {
		return filepath.Clean(cand)
	}
	wsCand := filepath.Join(wsRoot, filepath.FromSlash(p))
	if exists(wsCand) {
		return filepath.Clean(wsCand)
	}
	return filepath.Clean(cand)
}

func mergeSlices(a, b []string) []string {
	if len(a) == 0 && len(b) == 0 {
		return nil
	}
	out := make([]string, 0, len(a)+len(b))
	out = append(out, a...)
	out = append(out, b...)
	return out
}

// matchesPattern checks literal name / relative subpath / suffix rules from Antigravity manifests.
func matchesManifestPattern(pattern, itemName, relPath, fullPath string, stripExt bool) bool {
	pat := strings.TrimSpace(pattern)
	if pat == "" {
		return false
	}
	normRel := filepath.ToSlash(relPath)
	normFull := filepath.ToSlash(fullPath)
	if !strings.Contains(pat, "/") {
		if pat == itemName || pat == normRel {
			return true
		}
		if stripExt {
			return pat == strings.TrimSuffix(itemName, ".md") || pat == strings.TrimSuffix(normRel, ".md")
		}
		return false
	}
	if strings.HasPrefix(pat, "/") {
		return strings.HasSuffix(normFull, pat) || "/"+normRel == pat
	}
	return normRel == pat || strings.HasSuffix(normFull, "/"+pat)
}

func isIncludedByTarget(t manifestTarget, itemName, relPath, fullPath string, stripExt bool, globalExclude []string) bool {
	for _, pat := range globalExclude {
		if matchesManifestPattern(pat, itemName, relPath, fullPath, stripExt) {
			return false
		}
	}
	for _, pat := range t.exclude {
		if matchesManifestPattern(pat, itemName, relPath, fullPath, stripExt) {
			return false
		}
	}
	if len(t.includeOnly) == 0 {
		return true
	}
	for _, pat := range t.includeOnly {
		if matchesManifestPattern(pat, itemName, relPath, fullPath, stripExt) {
			return true
		}
	}
	return false
}

func isExcludedByGlobal(itemName, relPath, fullPath string, stripExt bool, globalExclude []string) bool {
	for _, pat := range globalExclude {
		if matchesManifestPattern(pat, itemName, relPath, fullPath, stripExt) {
			return true
		}
	}
	return false
}
