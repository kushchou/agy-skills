'use client';

import { useState } from 'react';
import { Check, Copy, Eye, EyeOff, ShieldCheck, Terminal } from 'lucide-react';

type InstallMethodId = 'brew' | 'go' | 'curl';

interface InstallMethod {
  id: InstallMethodId;
  label: string;
  badge?: string;
  command: string;
  note: string;
  dryRunCommand?: string;
}

const INSTALL_METHODS: InstallMethod[] = [
  {
    id: 'brew',
    label: 'Homebrew',
    badge: 'Recommended',
    command: 'brew install kushchou/tap/agy-skills',
    note: 'Signed macOS & Linux formula via GoReleaser. Easy upgrades via brew upgrade.',
  },
  {
    id: 'go',
    label: 'Go',
    command: 'go install github.com/kushchou/agy-skills/cmd/agy-skills@latest',
    note: 'Built directly from source and verified against proxy.golang.org & sum.golang.org.',
  },
  {
    id: 'curl',
    label: 'Verified Shell',
    command: 'curl -fsSL https://agy-skills.sh/install.sh | bash',
    dryRunCommand: 'curl -fsSL https://agy-skills.sh/install.sh | bash -s -- --dry-run',
    note: 'Downloads tagged GitHub Release tarball and verifies SHA-256 against checksums.txt.',
  },
];

export function Hero() {
  const [selectedId, setSelectedId] = useState<InstallMethodId>('brew');
  const [copiedKey, setCopiedKey] = useState<string | null>(null);
  const [showScript, setShowScript] = useState(false);
  const [scriptText, setScriptText] = useState<string | null>(null);
  const [scriptLoading, setScriptLoading] = useState(false);

  const active = INSTALL_METHODS.find((m) => m.id === selectedId) ?? INSTALL_METHODS[0];

  const handleCopy = async (text: string, key: string) => {
    try {
      await navigator.clipboard.writeText(text);
      setCopiedKey(key);
      setTimeout(() => setCopiedKey((prev) => (prev === key ? null : prev)), 1800);
    } catch {
      // Clipboard unavailable in restricted context
    }
  };

  const toggleInspectScript = async () => {
    const next = !showScript;
    setShowScript(next);
    if (next && scriptText === null) {
      setScriptLoading(true);
      try {
        const res = await fetch('/api/install');
        const txt = await res.text();
        setScriptText(txt);
      } catch {
        setScriptText('# Could not load /api/install. View web/public/install.sh on GitHub.');
      } finally {
        setScriptLoading(false);
      }
    }
  };

  return (
    <section className="relative overflow-hidden border-b border-white/10">
      <div
        aria-hidden="true"
        className="pointer-events-none absolute inset-x-0 -top-24 mx-auto h-72 max-w-3xl rounded-full bg-[#2F71E3]/15 blur-3xl"
      />

      <div className="relative mx-auto max-w-6xl px-4 py-16 sm:px-6 sm:py-24">
        <div className="mx-auto max-w-3xl text-center">
          <div className="mb-5 inline-flex items-center gap-2 rounded-full border border-white/10 bg-white/[0.04] px-3 py-1 font-mono text-xs text-slate-300">
            <span className="h-2 w-2 rounded-full bg-[#5FD787]" />
            Static Go binary · Zero .disabled/ moves · Mode 0600 config.json
          </div>

          <h1 className="text-3xl font-semibold tracking-tight text-white sm:text-5xl">
            Audit Antigravity budgets &amp; customizations from your terminal.
          </h1>

          <p className="mx-auto mt-4 max-w-2xl text-base leading-relaxed text-slate-400 sm:text-lg">
            Read-only discovery across workspace and global configs, separate 20k token gauges for{' '}
            <span className="font-mono text-slate-200">Customizations</span> and{' '}
            <span className="font-mono text-slate-200">Rules</span>, strict trigger/size linting,
            and a fast Bubble Tea TUI.
          </p>
        </div>

        <div className="mx-auto mt-10 max-w-2xl rounded-xl border border-white/10 bg-[#0E121A] p-4 shadow-2xl shadow-black/50 sm:p-5">
          <div className="flex flex-wrap items-center justify-between gap-2 border-b border-white/10 pb-3">
            <div className="flex flex-wrap items-center gap-1.5" role="tablist" aria-label="Install method">
              {INSTALL_METHODS.map((method) => {
                const isSelected = method.id === selectedId;
                return (
                  <button
                    key={method.id}
                    type="button"
                    role="tab"
                    aria-selected={isSelected}
                    onClick={() => setSelectedId(method.id)}
                    className={`inline-flex items-center gap-1.5 rounded-md px-3 py-1.5 text-xs font-medium transition ${
                      isSelected
                        ? 'bg-[#2F71E3] text-white'
                        : 'text-slate-400 hover:bg-white/5 hover:text-slate-200'
                    }`}
                  >
                    {method.label}
                    {method.badge && (
                      <span
                        className={`rounded px-1.5 py-0.5 text-[10px] ${
                          isSelected ? 'bg-white/20 text-white' : 'bg-white/10 text-slate-300'
                        }`}
                      >
                        {method.badge}
                      </span>
                    )}
                  </button>
                );
              })}
            </div>

            <button
              type="button"
              onClick={toggleInspectScript}
              className="inline-flex items-center gap-1.5 rounded-md border border-white/10 bg-white/[0.03] px-2.5 py-1 font-mono text-[11px] text-slate-300 transition hover:border-[#2F71E3]/60 hover:text-white"
            >
              {showScript ? <EyeOff className="h-3.5 w-3.5" /> : <Eye className="h-3.5 w-3.5" />}
              {showScript ? 'Hide install.sh' : 'Inspect install.sh'}
            </button>
          </div>

          <div className="mt-3 flex items-center justify-between gap-3 rounded-lg border border-white/10 bg-[#07090E] px-3.5 py-3">
            <div className="flex min-w-0 items-center gap-2.5">
              <Terminal className="h-4 w-4 shrink-0 text-[#2F71E3]" />
              <code className="overflow-x-auto whitespace-nowrap font-mono text-xs text-slate-100 sm:text-sm">
                {active.command}
              </code>
            </div>
            <button
              type="button"
              onClick={() => handleCopy(active.command, 'primary')}
              className="inline-flex shrink-0 items-center gap-1.5 rounded-md border border-white/10 bg-white/5 px-2.5 py-1 text-xs text-slate-300 transition hover:border-white/20 hover:text-white"
              aria-label="Copy install command"
            >
              {copiedKey === 'primary' ? (
                <>
                  <Check className="h-3.5 w-3.5 text-[#5FD787]" />
                  <span className="text-[#5FD787]">Copied</span>
                </>
              ) : (
                <>
                  <Copy className="h-3.5 w-3.5" />
                  <span>Copy</span>
                </>
              )}
            </button>
          </div>

          {active.dryRunCommand && (
            <div className="mt-2 flex items-center justify-between gap-3 rounded-lg border border-white/5 bg-[#07090E]/70 px-3.5 py-2">
              <div className="min-w-0 font-mono text-[11px] text-slate-400">
                <span className="mr-2 text-[#5FD787]">dry-run:</span>
                <span className="break-all text-slate-300">{active.dryRunCommand}</span>
              </div>
              <button
                type="button"
                onClick={() => handleCopy(active.dryRunCommand ?? '', 'dryrun')}
                className="shrink-0 rounded px-2 py-0.5 font-mono text-[11px] text-slate-400 transition hover:bg-white/5 hover:text-white"
              >
                {copiedKey === 'dryrun' ? 'Copied' : 'Copy'}
              </button>
            </div>
          )}

          <p className="mt-3 flex items-center gap-2 text-xs text-slate-400">
            <ShieldCheck className="h-4 w-4 shrink-0 text-[#5FD787]" />
            <span>{active.note}</span>
          </p>

          {showScript && (
            <div className="mt-3 rounded-lg border border-white/10 bg-[#07090E]">
              <div className="flex items-center justify-between border-b border-white/10 px-3 py-2 font-mono text-[11px] text-slate-400">
                <span>https://agy-skills.sh/install.sh</span>
                <a
                  href="/install.sh"
                  target="_blank"
                  rel="noreferrer"
                  className="text-[#2F71E3] hover:underline"
                >
                  Open raw
                </a>
              </div>
              <pre className="max-h-72 overflow-auto p-3 font-mono text-[11px] leading-relaxed text-slate-300">
                {scriptLoading ? 'Loading install.sh...' : scriptText}
              </pre>
            </div>
          )}
        </div>
      </div>
    </section>
  );
}
