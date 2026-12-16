'use client';

import { useState } from 'react';
import { Check, Copy, Terminal } from 'lucide-react';

interface CliExample {
  command: string;
  summary: string;
  output: string;
}

const CLI_EXAMPLES: CliExample[] = [
  {
    command: 'agy-skills status',
    summary: 'Inspect separate Customizations and Rules 20k token budgets plus top eviction risks.',
    output: `Antigravity Customizations Status
Workspace:       /Users/dev/project
Customizations:  [█████████░░░░░░░░░░░] 9527 / 20000 tokens (47.6%)
Rules:           [░░░░░░░░░░░░░░░░░░░░] 68 / 20000 tokens (0.3%)

  Skills:     19 active, 0 disabled (9 manual/0-tok)
  Plugins:    12 active (63 skills, ~6725 tok), 6 disabled
  Rules:      1 active (~68 tok), 3 disabled
  Subagents:  13 active (~836 tok), 1 disabled
  Lint:       0 error(s), 1 warning(s)
  Top eviction risk: adaptive (~248 tok), appfunctions (~223 tok)`,
  },
  {
    command: 'agy-skills lint',
    summary: 'Catch silent-discard rule triggers, >24 KB preloaded bodies, and manifest collisions.',
    output: `[WARN ] (skill) android-permissions-security: markdown body 29309 bytes exceeds 24000 byte preloaded body limit
        ~/.gemini/config/skills/android-permissions-security/SKILL.md

Summary: 0 error(s), 1 warning(s)`,
  },
  {
    command: 'agy-skills list --kind plugins',
    summary: 'View installed plugins, bundled component counts, and idle token cost.',
    output: `KIND    NAME                  STATE     SCOPE/PLUGIN                 MODE    IDLE TOK
plugin  android-cli-plugin    active    global (3s)                  plugin  314
plugin  canva                 disabled  global (0s/1mcp)             plugin  0
plugin  egm                   active    global (7s/10a)              plugin  0
plugin  vercel-plugin         active    global (40s/3a/1mcp/hooks)   plugin  3684`,
  },
  {
    command: 'agy-skills disable canva && agy-skills remove old-skill --yes',
    summary: 'Toggle in config.json (or via agy plugin) and require --yes for disk deletion.',
    output: `Disabled plugin "canva" (global via agy)
Removed skill "old-skill" (global)`,
  },
];

export function CliCheatsheet() {
  const [copiedCmd, setCopiedCmd] = useState<string | null>(null);

  const copyCommand = async (cmd: string) => {
    try {
      await navigator.clipboard.writeText(cmd);
      setCopiedCmd(cmd);
      setTimeout(() => setCopiedCmd((prev) => (prev === cmd ? null : prev)), 1800);
    } catch {
      // ignore clipboard errors
    }
  };

  return (
    <section id="cli" className="border-t border-white/10 bg-[#0B0E14]/60">
      <div className="mx-auto max-w-6xl px-4 py-16 sm:px-6">
        <div className="mb-8 max-w-2xl">
          <h2 className="text-xl font-semibold tracking-tight text-white sm:text-2xl">
            Scriptable CLI &amp; CI Linter
          </h2>
          <p className="mt-1 text-sm text-slate-400">
            Pass <span className="font-mono text-slate-200">--json</span> to any command for CI
            pipelines, or <span className="font-mono text-slate-200">-w &lt;path&gt;</span> to audit
            a specific workspace. Non-TTY runs fall back to <span className="font-mono text-slate-200">status</span>{' '}
            automatically.
          </p>
        </div>

        <div className="grid grid-cols-1 gap-4 lg:grid-cols-2">
          {CLI_EXAMPLES.map((ex) => (
            <div
              key={ex.command}
              className="flex flex-col overflow-hidden rounded-xl border border-white/10 bg-[#090B10]"
            >
              <div className="flex items-center justify-between gap-2 border-b border-white/10 bg-[#0E121A] px-4 py-2.5">
                <div className="flex min-w-0 items-center gap-2 font-mono text-xs text-slate-100">
                  <Terminal className="h-3.5 w-3.5 shrink-0 text-[#2F71E3]" />
                  <span className="truncate">{ex.command}</span>
                </div>
                <button
                  type="button"
                  onClick={() => copyCommand(ex.command)}
                  className="inline-flex shrink-0 items-center gap-1 rounded border border-white/10 bg-white/5 px-2 py-1 font-mono text-[11px] text-slate-300 transition hover:text-white"
                >
                  {copiedCmd === ex.command ? (
                    <>
                      <Check className="h-3 w-3 text-[#5FD787]" />
                      <span className="text-[#5FD787]">Copied</span>
                    </>
                  ) : (
                    <>
                      <Copy className="h-3 w-3" />
                      <span>Copy</span>
                    </>
                  )}
                </button>
              </div>
              <div className="border-b border-white/5 px-4 py-2 text-xs text-slate-400">
                {ex.summary}
              </div>
              <pre className="flex-1 overflow-x-auto p-4 font-mono text-[11px] leading-relaxed text-slate-300">
                {ex.output}
              </pre>
            </div>
          ))}
        </div>
      </div>
    </section>
  );
}
