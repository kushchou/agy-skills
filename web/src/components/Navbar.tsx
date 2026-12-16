import { Terminal, ArrowUpRight } from 'lucide-react';

export function Navbar() {
  return (
    <header className="sticky top-0 z-40 border-b border-white/10 bg-[#090B10]/85 backdrop-blur-md">
      <div className="mx-auto flex h-14 max-w-6xl items-center justify-between px-4 sm:px-6">
        <a href="#" className="flex items-center gap-2.5 text-sm font-semibold tracking-tight text-white">
          <span className="flex h-7 w-7 items-center justify-center rounded-md border border-[#2F71E3]/50 bg-[#2F71E3]/15 text-[#2F71E3]">
            <Terminal className="h-4 w-4" />
          </span>
          <span className="font-mono">agy-skills</span>
          <span className="hidden rounded-full border border-white/10 bg-white/5 px-2 py-0.5 font-mono text-[11px] font-normal text-slate-400 sm:inline-block">
            Go · Bubble Tea
          </span>
        </a>

        <nav className="flex items-center gap-5 text-sm text-slate-400">
          <a href="#preview" className="transition-colors hover:text-white">
            Preview
          </a>
          <a href="#cli" className="transition-colors hover:text-white">
            CLI
          </a>
          <a href="#trust" className="transition-colors hover:text-white">
            Trust
          </a>
          <a
            href="https://github.com/kushchou/agy-skills"
            target="_blank"
            rel="noreferrer"
            className="inline-flex items-center gap-1 rounded-md border border-white/15 bg-white/5 px-3 py-1.5 text-xs font-medium text-slate-200 transition hover:border-[#2F71E3]/60 hover:bg-[#2F71E3]/10 hover:text-white"
          >
            GitHub
            <ArrowUpRight className="h-3.5 w-3.5" />
          </a>
        </nav>
      </div>
    </header>
  );
}
