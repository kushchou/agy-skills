import { FileCheck2, Lock, PackageCheck, Shield } from 'lucide-react';

const TRUST_ITEMS = [
  {
    icon: Shield,
    title: 'Strictly read-only discovery',
    body: 'Never creates .disabled/ folders or moves files on disk during status, list, lint, or TUI startup.',
  },
  {
    icon: Lock,
    title: 'Mode 0600 atomic state',
    body: 'Writes config.json via temp-file fsync + rename at mode 0600 while preserving userSettings, or delegates global plugins to agy plugin.',
  },
  {
    icon: FileCheck2,
    title: 'SHA-256 & provenance attested',
    body: 'Release archives are built cleanly in GitHub Actions by GoReleaser with checksums.txt and SLSA build provenance.',
  },
  {
    icon: PackageCheck,
    title: 'Single static Go binary',
    body: 'Zero Python runtime, zero pip dependencies, instant startup on macOS and Linux (arm64 & amd64).',
  },
];

export function SecurityStrip() {
  return (
    <section id="trust" className="border-t border-white/10">
      <div className="mx-auto max-w-6xl px-4 py-16 sm:px-6">
        <div className="mb-8 max-w-2xl">
          <h2 className="text-xl font-semibold tracking-tight text-white sm:text-2xl">
            Built to Be Audited
          </h2>
          <p className="mt-1 text-sm text-slate-400">
            Verify any release archive locally with{' '}
            <code className="rounded bg-white/5 px-1.5 py-0.5 font-mono text-xs text-slate-200">
              gh attestation verify agy-skills_darwin_arm64.tar.gz -R kushchou/agy-skills
            </code>
            .
          </p>
        </div>

        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
          {TRUST_ITEMS.map((item) => {
            const Icon = item.icon;
            return (
              <div
                key={item.title}
                className="rounded-xl border border-white/10 bg-[#0D1118] p-5"
              >
                <div className="mb-3 inline-flex h-9 w-9 items-center justify-center rounded-lg border border-[#2F71E3]/30 bg-[#2F71E3]/10 text-[#2F71E3]">
                  <Icon className="h-4 w-4" />
                </div>
                <h3 className="text-sm font-semibold text-white">{item.title}</h3>
                <p className="mt-1.5 text-xs leading-relaxed text-slate-400">{item.body}</p>
              </div>
            );
          })}
        </div>
      </div>
    </section>
  );
}
