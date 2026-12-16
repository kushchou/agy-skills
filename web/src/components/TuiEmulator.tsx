'use client';

import { useMemo, useState } from 'react';
import { INITIAL_TUI_ITEMS, ScopeKind, TuiItem, TuiTab } from '@/data/tuiData';
import { RotateCcw, Search } from 'lucide-react';

const TABS: { id: TuiTab; num: string; label: string }[] = [
  { id: 'plugins', num: '1', label: 'Plugins' },
  { id: 'rules', num: '2', label: 'Rules' },
  { id: 'skills', num: '3', label: 'Skills' },
  { id: 'agents', num: '4', label: 'Agents' },
];

const SCOPE_ORDER: ('all' | ScopeKind)[] = ['all', 'workspace', 'global'];
const BUDGET_LIMIT = 20000;

function BudgetBar({ label, used, limit }: { label: string; used: number; limit: number }) {
  const ratio = Math.min(1, used / limit);
  const pct = ((used / limit) * 100).toFixed(1);
  const barColor =
    ratio >= 0.9 ? 'bg-[#DE5555]' : ratio >= 0.7 ? 'bg-amber-400' : 'bg-[#5FD787]';

  return (
    <div className="flex flex-wrap items-center gap-3 font-mono text-xs">
      <span className="w-28 text-slate-300">{label}</span>
      <div className="h-2.5 w-36 overflow-hidden rounded-sm bg-white/10 sm:w-44">
        <div
          className={`h-full transition-all duration-300 ${barColor}`}
          style={{ width: `${Math.max(ratio > 0 ? 2 : 0, ratio * 100)}%` }}
        />
      </div>
      <span className="text-slate-300">
        {used.toLocaleString()} / {limit.toLocaleString()}{' '}
        <span className="text-slate-500">({pct}%)</span>
      </span>
    </div>
  );
}

export function TuiEmulator() {
  const [items, setItems] = useState<TuiItem[]>(INITIAL_TUI_ITEMS);
  const [activeTab, setActiveTab] = useState<TuiTab>('plugins');
  const [scopeIdx, setScopeIdx] = useState(0);
  const [query, setQuery] = useState('');
  const [selectedId, setSelectedId] = useState<string>('plugin:vercel-plugin');
  const [statusToast, setStatusToast] = useState<string>(
    'Click any row or press Space to toggle enabled state in config.json'
  );

  const scopeFilter = SCOPE_ORDER[scopeIdx];

  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase();
    return items.filter((it) => {
      if (it.tab !== activeTab) return false;
      if (scopeFilter !== 'all' && it.scope !== scopeFilter) return false;
      if (!q) return true;
      return (
        it.name.toLowerCase().includes(q) ||
        it.displayName.toLowerCase().includes(q) ||
        it.description.toLowerCase().includes(q)
      );
    });
  }, [items, activeTab, scopeFilter, query]);

  const selected: TuiItem | undefined =
    filtered.find((it) => it.id === selectedId) ?? filtered[0];

  const budgets = useMemo(() => {
    let customUsed = 0;
    let rulesUsed = 0;
    let warnings = 0;
    for (const it of items) {
      if (it.lintWarning) warnings++;
      if (!it.enabled) continue;
      if (it.budgetTarget === 'rules') {
        rulesUsed += it.idleTokens;
      } else {
        customUsed += it.idleTokens;
      }
    }
    return { customUsed, rulesUsed, warnings };
  }, [items]);

  const switchTab = (tab: TuiTab) => {
    setActiveTab(tab);
    const first = items.find(
      (it) => it.tab === tab && (scopeFilter === 'all' || it.scope === scopeFilter)
    );
    if (first) setSelectedId(first.id);
  };

  const toggleItem = (target: TuiItem) => {
    const nextEnabled = !target.enabled;
    setItems((prev) =>
      prev.map((it) => (it.id === target.id ? { ...it, enabled: nextEnabled } : it))
    );
    const verb = nextEnabled ? 'Enabled' : 'Disabled';
    const via = target.tab === 'plugins' ? ' (via agy plugin)' : ' in config.json';
    setStatusToast(`${verb} ${target.name}${via}`);
  };

  const resetDemo = () => {
    setItems(INITIAL_TUI_ITEMS);
    setActiveTab('plugins');
    setScopeIdx(0);
    setQuery('');
    setSelectedId('plugin:vercel-plugin');
    setStatusToast('Reset interactive preview');
  };

  return (
    <section id="preview" className="mx-auto max-w-6xl px-4 py-16 sm:px-6">
      <div className="mb-6 flex flex-wrap items-end justify-between gap-4">
        <div>
          <h2 className="text-xl font-semibold tracking-tight text-white sm:text-2xl">
            Interactive 2-Pane TUI Preview
          </h2>
          <p className="mt-1 text-sm text-slate-400">
            Four focused tabs (<span className="font-mono text-slate-300">Plugins</span>,{' '}
            <span className="font-mono text-slate-300">Rules</span>,{' '}
            <span className="font-mono text-slate-300">Skills</span>,{' '}
            <span className="font-mono text-slate-300">Agents</span>). Plugin skills stay inside
            their parent bundle; manual skills cost <span className="font-mono text-slate-300">0</span>{' '}
            idle tokens.
          </p>
        </div>

        <button
          type="button"
          onClick={resetDemo}
          className="inline-flex items-center gap-1.5 rounded-md border border-white/10 bg-white/5 px-3 py-1.5 text-xs text-slate-300 transition hover:border-white/20 hover:text-white"
        >
          <RotateCcw className="h-3.5 w-3.5" />
          Reset state
        </button>
      </div>

      <div className="overflow-hidden rounded-xl border border-white/15 bg-[#0B0E14] shadow-2xl shadow-black/60">
        {/* Window title bar */}
        <div className="flex items-center justify-between border-b border-white/10 bg-[#10141D] px-4 py-2.5">
          <div className="flex items-center gap-2">
            <span className="h-3 w-3 rounded-full bg-[#DE5555]/80" />
            <span className="h-3 w-3 rounded-full bg-amber-400/80" />
            <span className="h-3 w-3 rounded-full bg-[#5FD787]/80" />
            <span className="ml-2 font-mono text-xs text-slate-400">agy-skills — ~/workspace</span>
          </div>
          <span className="font-mono text-[11px] text-amber-400">
            ! {budgets.warnings} warn
          </span>
        </div>

        {/* TUI Header + Dual 20k Budget Bars */}
        <div className="space-y-2 border-b border-white/10 px-4 py-3">
          <div className="flex flex-wrap items-center justify-between gap-2 font-mono text-xs">
            <span>
              <span className="font-bold text-[#2F71E3]">agy-skills</span>
              <span className="text-slate-500"> · agy-skills.sh</span>
            </span>
            <span className="text-slate-400">
              {items.filter((i) => i.tab === 'plugins' && i.enabled).length} plugins ·{' '}
              {items.filter((i) => i.tab === 'rules' && i.enabled).length} rules ·{' '}
              {items.filter((i) => i.tab === 'skills' && i.enabled).length} skills (
              {items.filter((i) => i.tab === 'skills' && i.manual).length} manual)
            </span>
          </div>

          <div className="flex flex-col gap-1.5 sm:flex-row sm:items-center sm:justify-between">
            <BudgetBar label="Customizations" used={budgets.customUsed} limit={BUDGET_LIMIT} />
            <BudgetBar label="Rules" used={budgets.rulesUsed} limit={BUDGET_LIMIT} />
          </div>
        </div>

        {/* Tab Bar + Filter */}
        <div className="flex flex-wrap items-center justify-between gap-3 border-b border-white/10 bg-[#0D1118] px-4 py-2">
          <div className="flex flex-wrap items-center gap-1" role="tablist" aria-label="TUI tabs">
            {TABS.map((t) => {
              const isActive = t.id === activeTab;
              return (
                <button
                  key={t.id}
                  type="button"
                  role="tab"
                  aria-selected={isActive}
                  onClick={() => switchTab(t.id)}
                  className={`rounded px-2.5 py-1 font-mono text-xs transition ${
                    isActive
                      ? 'bg-[#2F71E3] font-semibold text-white'
                      : 'text-slate-400 hover:bg-white/5 hover:text-slate-200'
                  }`}
                >
                  {t.num}:{t.label}
                </button>
              );
            })}
          </div>

          <div className="flex items-center gap-2">
            <div className="relative">
              <Search className="pointer-events-none absolute left-2 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-slate-500" />
              <input
                type="text"
                value={query}
                onChange={(e) => setQuery(e.target.value)}
                placeholder="Filter (/)"
                className="w-36 rounded border border-white/10 bg-[#07090E] py-1 pl-7 pr-2 font-mono text-xs text-slate-200 placeholder:text-slate-500 focus:border-[#2F71E3] focus:outline-none sm:w-44"
              />
            </div>
            <button
              type="button"
              onClick={() => setScopeIdx((prev) => (prev + 1) % SCOPE_ORDER.length)}
              className="rounded border border-white/10 bg-white/[0.03] px-2.5 py-1 font-mono text-xs text-slate-300 transition hover:border-[#2F71E3]/60"
            >
              Scope: {scopeFilter}
            </button>
          </div>
        </div>

        {/* 2-Pane Split */}
        <div className="grid grid-cols-1 gap-3 p-3 md:grid-cols-12">
          {/* Left List Pane */}
          <div className="rounded-lg border border-[#2F71E3] bg-[#080A0F] p-2 md:col-span-5">
            {filtered.length === 0 ? (
              <div className="p-4 font-mono text-xs text-slate-500">
                No matching items in this scope/filter.
              </div>
            ) : (
              <ul className="space-y-0.5 font-mono text-xs">
                {filtered.map((it) => {
                  const isSelected = selected?.id === it.id;
                  const dotColor = !it.enabled
                    ? 'text-[#DE5555]'
                    : it.manual
                      ? 'text-sky-400'
                      : 'text-[#5FD787]';
                  const dotChar = !it.enabled ? '○' : it.manual ? '◐' : '●';

                  return (
                    <li key={it.id}>
                      <button
                        type="button"
                        onClick={() => setSelectedId(it.id)}
                        className={`flex w-full items-center justify-between rounded px-2 py-1.5 text-left transition ${
                          isSelected
                            ? 'bg-[#1D2D44] font-semibold text-white'
                            : 'text-slate-300 hover:bg-white/[0.04]'
                        }`}
                      >
                        <span className="flex min-w-0 items-center gap-2">
                          <span className={dotColor}>{dotChar}</span>
                          <span className="text-slate-500">
                            {it.kindTag}
                            {it.lintWarning ? '!' : ''}
                          </span>
                          <span className="truncate">{it.name}</span>
                        </span>
                        <span className="ml-2 shrink-0 text-slate-400">{it.idleTokens} tok</span>
                      </button>
                    </li>
                  );
                })}
              </ul>
            )}
          </div>

          {/* Right Inspector Pane */}
          <div className="flex flex-col justify-between rounded-lg border border-white/15 bg-[#080A0F] p-3.5 font-mono text-xs md:col-span-7">
            {selected ? (
              <div className="space-y-2.5">
                <div className="flex flex-wrap items-start justify-between gap-2">
                  <div>
                    <span className="text-sm font-bold text-[#2F71E3]">{selected.displayName}</span>
                    <span className="ml-2 text-slate-500">({selected.tab.slice(0, -1)})</span>
                  </div>
                  <button
                    type="button"
                    onClick={() => toggleItem(selected)}
                    className={`rounded border px-2.5 py-1 text-[11px] font-medium transition ${
                      selected.enabled
                        ? 'border-[#DE5555]/40 bg-[#DE5555]/10 text-[#DE5555] hover:bg-[#DE5555]/20'
                        : 'border-[#5FD787]/40 bg-[#5FD787]/10 text-[#5FD787] hover:bg-[#5FD787]/20'
                    }`}
                  >
                    {selected.enabled ? 'Space: Disable' : 'Space: Enable'}
                  </button>
                </div>

                <div className="text-slate-300">
                  State:{' '}
                  <span className={selected.enabled ? 'font-bold text-[#5FD787]' : 'font-bold text-[#DE5555]'}>
                    {selected.enabled ? 'active' : 'disabled'}
                  </span>{' '}
                  <span className="text-slate-500">·</span> Source: {selected.source}
                </div>

                {selected.tab === 'plugins' && (
                  <>
                    <div className="text-slate-300">
                      Ver: {selected.version ?? '-'} · Idle: {selected.idleTokens} tok
                    </div>
                    <div className="text-slate-300">Bundle: {selected.bundleSummary}</div>
                    {selected.mcpServers && selected.mcpServers.length > 0 && (
                      <div className="text-slate-300">MCP: {selected.mcpServers.join(', ')}</div>
                    )}
                    {selected.bundledSkills && selected.bundledSkills.length > 0 && (
                      <div className="pt-1">
                        <div className="text-slate-500">Bundled skills (toggle parent plugin):</div>
                        <ul className="mt-1 space-y-0.5 text-slate-300">
                          {selected.bundledSkills.map((sk) => (
                            <li key={sk.name}>
                              • {sk.name} <span className="text-slate-500">({sk.tokens} tok)</span>
                            </li>
                          ))}
                        </ul>
                      </div>
                    )}
                  </>
                )}

                {selected.tab === 'skills' && (
                  <>
                    <div className="text-slate-300">Mode: {selected.mode}</div>
                    <div className="text-slate-300">
                      Tokens: {selected.idleTokens} idle · {selected.bodyTokens} body ({selected.lines}{' '}
                      lines, {selected.sizeBytes} B)
                    </div>
                  </>
                )}

                {selected.tab === 'rules' && (
                  <>
                    <div className="text-slate-300">
                      Trigger: {selected.mode} · Idle: {selected.idleTokens} tok
                    </div>
                    <div className="text-slate-300">
                      Size: {selected.sizeBytes} B (expanded {selected.expandedBytes} B / 24000 B)
                    </div>
                  </>
                )}

                {selected.tab === 'agents' && (
                  <div className="text-slate-300">Tokens: {selected.idleTokens} idle</div>
                )}

                <div className="pt-1">
                  <div className="text-slate-500">Description:</div>
                  <p className="mt-0.5 leading-relaxed text-slate-300">{selected.description}</p>
                </div>

                <div>
                  <div className="text-slate-500">Path:</div>
                  <div className="mt-0.5 break-all text-slate-400">{selected.path}</div>
                </div>

                {selected.lintWarning && (
                  <div className="rounded border border-amber-400/30 bg-amber-400/10 px-2.5 py-1.5 text-amber-300">
                    ! {selected.lintWarning}
                  </div>
                )}
              </div>
            ) : (
              <div className="text-slate-500">Select an item from the left pane.</div>
            )}
          </div>
        </div>

        {/* Footer */}
        <div className="border-t border-white/10 bg-[#0D1118] px-4 py-2 font-mono text-[11px]">
          <div className="text-[#5FD787]">{statusToast}</div>
          <div className="mt-1 flex flex-wrap gap-x-4 gap-y-1 text-slate-400">
            <span>
              <strong className="text-[#2F71E3]">↑↓/jk</strong> move
            </span>
            <span>
              <strong className="text-[#2F71E3]">Space</strong> toggle
            </span>
            <span>
              <strong className="text-[#2F71E3]">d</strong> remove
            </span>
            <span>
              <strong className="text-[#2F71E3]">/</strong> filter
            </span>
            <span>
              <strong className="text-[#2F71E3]">s</strong> scope
            </span>
            <span>
              <strong className="text-[#2F71E3]">Tab/1-4</strong> tab
            </span>
            <span>
              <strong className="text-[#2F71E3]">r</strong> refresh
            </span>
            <span>
              <strong className="text-[#2F71E3]">q</strong> quit
            </span>
          </div>
        </div>
      </div>
    </section>
  );
}
