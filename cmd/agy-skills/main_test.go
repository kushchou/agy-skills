package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kushchou/agy-skills/internal/config"
)

func TestCLISurfaceAndMutations(t *testing.T) {
	home := t.TempDir()
	ws := t.TempDir()
	if err := os.MkdirAll(filepath.Join(ws, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}

	writeTestFile(t, filepath.Join(home, ".gemini", "config", "skills", "coach-mode", "SKILL.md"), `---
name: coach-mode
description: Manual coach skill.
disable-model-invocation: true
---

# Coach Mode
`)
	writeTestFile(t, filepath.Join(home, ".gemini", "config", "skills", "auto-helper", "SKILL.md"), `---
name: auto-helper
description: Runs automatically on prompts.
---

# Auto Helper
`)
	writeTestFile(t, filepath.Join(home, ".gemini", "config", "rules", "plain.md"), `---
name: plain
description: Plain language.
trigger: always_on
---

Use plain language.
`)

	// 1. status --json verifies dual budgets and 0 idle tokens for manual skills.
	var out, errBuf bytes.Buffer
	code := run([]string{"--home", home, "-w", ws, "--json", "status"}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("status exited %d: %s", code, errBuf.String())
	}
	var statusPayload map[string]any
	if err := json.Unmarshal(out.Bytes(), &statusPayload); err != nil {
		t.Fatalf("unmarshal status JSON: %v", err)
	}
	b := statusPayload["budget"].(map[string]any)
	if int(b["skills_manual"].(float64)) != 1 {
		t.Fatalf("expected skills_manual=1, got %v", b["skills_manual"])
	}
	if int(b["rules_used"].(float64)) == 0 || int(b["customizations_used"].(float64)) == 0 {
		t.Fatalf("expected non-zero separated budgets, got %v", b)
	}

	// 2. disable updates config.json without moving folder.
	out.Reset()
	errBuf.Reset()
	code = run([]string{"--home", home, "-w", ws, "disable", "auto-helper"}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("disable exited %d: %s", code, errBuf.String())
	}
	if _, err := os.Stat(filepath.Join(home, ".gemini", "config", "skills", "auto-helper")); err != nil {
		t.Fatalf("expected auto-helper folder to stay on disk: %v", err)
	}
	cfg, err := config.Read(config.GlobalPath(home))
	if err != nil {
		t.Fatal(err)
	}
	if config.IsEnabled(cfg, config.SectionSkills, "auto-helper") {
		t.Fatal("expected auto-helper disabled in config.json")
	}

	// 3. remove refuses without --yes, succeeds with --yes.
	out.Reset()
	errBuf.Reset()
	code = run([]string{"--home", home, "-w", ws, "remove", "auto-helper"}, &out, &errBuf)
	if code != 2 {
		t.Fatalf("expected exit 2 without --yes, got %d", code)
	}

	out.Reset()
	errBuf.Reset()
	code = run([]string{"--home", home, "-w", ws, "remove", "auto-helper", "--yes"}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("remove --yes exited %d: %s", code, errBuf.String())
	}
	if _, err := os.Stat(filepath.Join(home, ".gemini", "config", "skills", "auto-helper")); !os.IsNotExist(err) {
		t.Fatal("expected auto-helper folder removed from disk")
	}

	// 4. lint exits 0 on valid skills and rules.
	out.Reset()
	errBuf.Reset()
	code = run([]string{"--home", home, "-w", ws, "lint"}, &out, &errBuf)
	if code != 0 || !strings.Contains(out.String(), "passed lint") {
		t.Fatalf("lint failed (code=%d): %s", code, out.String())
	}

	// 5. --version exits 0 and prints version info.
	out.Reset()
	errBuf.Reset()
	code = run([]string{"--version"}, &out, &errBuf)
	if code != 0 || !strings.Contains(out.String(), "agy-skills ") {
		t.Fatalf("--version failed (code=%d): %s", code, out.String())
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
