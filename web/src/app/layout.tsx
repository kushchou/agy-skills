import type { Metadata } from 'next';
import { Geist, Geist_Mono } from 'next/font/google';
import './globals.css';

const geistSans = Geist({
  variable: '--font-geist-sans',
  subsets: ['latin'],
});

const geistMono = Geist_Mono({
  variable: '--font-geist-mono',
  subsets: ['latin'],
});

export const metadata: Metadata = {
  title: 'agy-skills — Antigravity Customizations Manager & Budget Auditor',
  description:
    'Single static Go binary for Google Antigravity: read-only discovery, separate 20k token budgets for Customizations and Rules, strict linter, and Bubble Tea 2-pane TUI.',
  keywords: [
    'antigravity',
    'agy-skills',
    'skills',
    'rules',
    'plugins',
    'bubbletea',
    'go cli',
    'context budget',
  ],
  authors: [{ name: 'Kushagra Choudhary' }],
  openGraph: {
    title: 'agy-skills — Antigravity Customizations Manager & Budget Auditor',
    description:
      'Read-only customization discovery, separate 20k budgets, strict linter, and Bubble Tea TUI for Google Antigravity.',
    url: 'https://agy-skills.sh',
    siteName: 'agy-skills',
    type: 'website',
  },
  twitter: {
    card: 'summary_large_image',
    title: 'agy-skills — Antigravity Customizations Manager',
    description:
      'Single Go binary for auditing Antigravity skills, rules, plugins, and 20k token budgets.',
  },
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="en" className={`${geistSans.variable} ${geistMono.variable} dark scroll-smooth`}>
      <body className="min-h-screen bg-[#090B10] text-slate-100 font-sans antialiased">
        {children}
      </body>
    </html>
  );
}
