"""AI-friendly documentation output for the --ai flag in agy-skills."""

from agy_skills import __version__

AI_DOCS = """# AGY-SKILLS CLI - AI Agent Guide

Tool: `agy-skills` (v{version})
Role: Antigravity & Gemini CLI context manager (skills, rules, subagents, token budgets).

## CRITICAL: Execution Invariants

1. **Scope Precedence**: `workspace` (`.agents/`, `.gemini/`) shadows `global` (`~/.gemini/antigravity/`, `~/.gemini/`).
2. **Token Budget Cap**: Hard cap of 20,000 active tokens.
   - **Skills**: Billed by frontmatter `description` length in active context registry (~1 tok / 3.5 chars); raw content loads only on invocation.
   - **Rules**: Billed by full file length (~1 tok / 3.5 chars). Must remain < 24 KB.
3. **Structured Output**: Use `--json` for deterministic machine consumption without terminal ANSI codes.

## Command Reference

| Command | Shorthand | Flags | Description |
|---|---|---|---|
| `agy-skills status` | `agy-skills -s` | `--json` | Context token gauge, active counts, compliance audit |
| `agy-skills list` | `agy-skills -l` | `-w`, `-g`, `--scope [workspace|global]`, `--json` | Enumerate skills, rules, and subagents |
| `agy-skills info <name>` | `agy-skills --info <name>` | `--json` | Deep inspection of frontmatter, paths, tokens, errors |
| `agy-skills enable <name>` | - | `-w`, `-g`, `--scope [workspace|global]` | Activate skill/rule (unmoves from `.disabled/`) |
| `agy-skills disable <name>` | - | `-w`, `-g`, `--scope [workspace|global]` | Deactivate skill/rule (moves to `.disabled/`) |
| `agy-skills lint` | `agy-skills -v` | - | Validate syntax, frontmatter, and 24 KB rule cap |
| `agy-skills --ai` | `agy-skills ai` | - | Output this AI documentation guide |

## Machine-Readable JSON Schema (`--json`)

- **`status --json`**: `{"workspace_root": str, "token_budget": 20000, "active_tokens": int, "usage_pct": float, "is_compliant": bool, "summary": {"skills": {"active": int, "total": int}, ...}}`
- **`list --json`**: `{"workspace_root": str, "token_budget": int, "active_tokens": int, "skills": [{"name", "scope", "active", "tokens", "path", "valid", "description", "is_overridden"}], "rules": [...], "subagents": [...]}`
- **`info <name> --json`**: `{"name": str, "type": "skill"|"rule"|"subagent", "scope": "workspace"|"global", "active": bool, "tokens": int, "path": str, "valid": bool, "validation_errors": list[str], ...}`

## Common Agent Workflows

```bash
# 1. Audit context consumption before prompt construction
agy-skills status --json

# 2. Discover available workspace capabilities
agy-skills list -w --json

# 3. Inspect a specific skill before triggering it
agy-skills info <skill-name> --json

# 4. Prune unnecessary context to stay under 20k token ceiling
agy-skills disable <skill-or-rule-name> -w

# 5. Verify configuration integrity after adding/modifying skills
agy-skills lint
```

## Exit Codes & Troubleshooting

| Exit Code | Cause | AI Action |
|---|---|---|
| `0` | Success / All items valid | Proceed with next task. |
| `1` | Validation error (`lint`) or item not found | Parse error output; verify file names or fix YAML frontmatter / size caps. |
| `130` | SIGINT / Aborted | Do not retry automatically unless directed. |

## Golden Rules for AI Agents

1. **Never parse stdout tables with regex when `--json` is available.**
2. **Check `is_valid`**: If `false`, inspect `validation_errors` before attempting to use the skill.
3. **Target scope explicitly (`-w` or `-g`)** when enabling/disabling to avoid ambiguous shadow mutations.
4. **Enforce Rule Size Limits**: Rules exceeding 24,576 bytes fail validation (`lint`) and degrade context.
"""


def print_ai_docs() -> None:
    """Print the AI-friendly documentation for agy-skills."""
    print(AI_DOCS.replace("{version}", __version__).strip())
