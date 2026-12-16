package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWorkspacePathResolution(t *testing.T) {
	t.Run("defaults to .agents/config.json", func(t *testing.T) {
		ws := t.TempDir()
		want := filepath.Join(ws, ".agents", "config.json")
		if got := WorkspacePath(ws); got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	})

	t.Run("falls back to .gemini/config.json when .gemini exists", func(t *testing.T) {
		ws := t.TempDir()
		if err := os.MkdirAll(filepath.Join(ws, ".gemini"), 0o755); err != nil {
			t.Fatal(err)
		}
		want := filepath.Join(ws, ".gemini", "config.json")
		if got := WorkspacePath(ws); got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	})

	t.Run("prefers existing .agents/config.json over .gemini/config.json", func(t *testing.T) {
		ws := t.TempDir()
		for _, dir := range []string{".agents", ".gemini"} {
			p := filepath.Join(ws, dir, "config.json")
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p, []byte("{}"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		want := filepath.Join(ws, ".agents", "config.json")
		if got := WorkspacePath(ws); got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	})
}

func TestReadWritePreservesUnknownAndProvenanceFields(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.json")

	initial := `{
  "userSettings": {
    "model": "gemini-4"
  },
  "plugins": {
    "vercel-plugin": {
      "installProvenance": {
        "installedAt": "2026-12-10T01:14:50Z"
      },
      "installedFrom": {
        "id": "antigravity-plugins-partners/plugin/vercel-plugin"
      }
    }
  }
}
`
	if err := os.WriteFile(cfgPath, []byte(initial), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Read(cfgPath)
	if err != nil {
		t.Fatalf("Read failed: %v", err)
	}

	if !IsEnabled(cfg, SectionPlugins, "vercel-plugin") {
		t.Fatal("expected plugin with omitted enabled field to default to true")
	}

	SetEnabled(cfg, SectionPlugins, "vercel-plugin", false)
	SetEnabled(cfg, SectionSkills, "coach-mode", false)
	if err := WriteAtomic(cfgPath, cfg); err != nil {
		t.Fatalf("WriteAtomic failed: %v", err)
	}

	reloaded, err := Read(cfgPath)
	if err != nil {
		t.Fatalf("re-Read failed: %v", err)
	}

	if IsEnabled(reloaded, SectionPlugins, "vercel-plugin") {
		t.Fatal("expected vercel-plugin to be disabled after SetEnabled(false)")
	}
	if IsEnabled(reloaded, SectionSkills, "coach-mode") {
		t.Fatal("expected coach-mode to be disabled")
	}
	if _, ok := reloaded["userSettings"].(map[string]any); !ok {
		t.Fatal("expected userSettings to be preserved")
	}
	plugins := reloaded["plugins"].(map[string]any)
	vp := plugins["vercel-plugin"].(map[string]any)
	if _, ok := vp["installProvenance"].(map[string]any); !ok {
		t.Fatal("expected installProvenance to be preserved")
	}
	if _, ok := vp["installedFrom"].(map[string]any); !ok {
		t.Fatal("expected installedFrom to be preserved")
	}

	if !DeleteEntry(reloaded, SectionPlugins, "vercel-plugin") {
		t.Fatal("expected DeleteEntry to return true")
	}
	if DeleteEntry(reloaded, SectionPlugins, "vercel-plugin") {
		t.Fatal("expected second DeleteEntry to return false")
	}
}

func TestReadMissingAndInvalidJSON(t *testing.T) {
	dir := t.TempDir()

	cfg, err := Read(filepath.Join(dir, "missing.json"))
	if err != nil {
		t.Fatalf("missing file should not error: %v", err)
	}
	if len(cfg) != 0 {
		t.Fatalf("expected empty map, got %v", cfg)
	}

	badPath := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(badPath, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Read(badPath); err == nil {
		t.Fatal("expected parse error for invalid JSON")
	}

	nullPath := filepath.Join(dir, "null.json")
	if err := os.WriteFile(nullPath, []byte("null"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Read(nullPath); err == nil {
		t.Fatal("expected error for non-object JSON")
	}
}
