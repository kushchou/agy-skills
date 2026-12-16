export function Footer() {
  return (
    <footer className="border-t border-white/10 bg-[#07090E]">
      <div className="mx-auto flex max-w-6xl flex-col items-start justify-between gap-4 px-4 py-8 text-xs text-slate-500 sm:flex-row sm:items-center sm:px-6">
        <div>
          <span className="font-mono text-slate-300">agy-skills</span> · MIT License ·{' '}
          <a
            href="https://github.com/kushchou/agy-skills"
            target="_blank"
            rel="noreferrer"
            className="text-slate-400 hover:text-white"
          >
            github.com/kushchou/agy-skills
          </a>
        </div>

        <div className="flex flex-wrap items-center gap-5 font-mono">
          <a
            href="https://github.com/kushchou/agy-skills/releases"
            target="_blank"
            rel="noreferrer"
            className="hover:text-slate-300"
          >
            Releases
          </a>
          <a href="/install.sh" target="_blank" rel="noreferrer" className="hover:text-slate-300">
            install.sh
          </a>
          <a
            href="https://pkg.go.dev/github.com/kushchou/agy-skills"
            target="_blank"
            rel="noreferrer"
            className="hover:text-slate-300"
          >
            pkg.go.dev
          </a>
        </div>
      </div>
    </footer>
  );
}
