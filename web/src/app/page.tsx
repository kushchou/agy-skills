import { Navbar } from '@/components/Navbar';
import { Hero } from '@/components/Hero';
import { TuiEmulator } from '@/components/TuiEmulator';
import { CliCheatsheet } from '@/components/CliCheatsheet';
import { SecurityStrip } from '@/components/SecurityStrip';
import { Footer } from '@/components/Footer';

export default function Home() {
  return (
    <div className="min-h-screen bg-[#090B10] text-slate-100 selection:bg-[#2F71E3] selection:text-white">
      <Navbar />
      <main>
        <Hero />
        <TuiEmulator />
        <CliCheatsheet />
        <SecurityStrip />
      </main>
      <Footer />
    </div>
  );
}
