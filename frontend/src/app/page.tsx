"use client";

import { ScanLine, Shield, Sparkles, Zap } from "lucide-react";
import { UrlAnalyzer, ScanProgressBar } from "@/components/url-analyzer";
import { ReportView } from "@/components/report-view";
import { useScanStore } from "@/store/scan-store";

export default function HomePage() {
  const report = useScanStore((s) => s.report);

  return (
    <div className="flex flex-col min-h-screen bg-grid">
      <header className="border-b border-zinc-800/50 backdrop-blur-xl bg-zinc-950/80 sticky top-0 z-50">
        <div className="max-w-6xl mx-auto px-6 py-4 flex items-center justify-between">
          <div className="flex items-center gap-2">
            <div className="w-8 h-8 rounded-lg bg-gradient-to-br from-violet-500 to-cyan-400 flex items-center justify-center">
              <ScanLine className="w-4 h-4 text-white" />
            </div>
            <span className="font-semibold text-zinc-100">Health Score AI</span>
          </div>
          <nav className="hidden sm:flex items-center gap-6 text-sm text-zinc-500">
            <span className="flex items-center gap-1.5">
              <Zap className="w-3.5 h-3.5" /> Performance
            </span>
            <span className="flex items-center gap-1.5">
              <Shield className="w-3.5 h-3.5" /> Security
            </span>
            <span className="flex items-center gap-1.5">
              <Sparkles className="w-3.5 h-3.5" /> AI Insights
            </span>
          </nav>
        </div>
      </header>

      <main className="flex-1">
        <section className="relative px-6 pt-20 pb-16 md:pt-32 md:pb-24">
          <div className="absolute inset-0 bg-gradient-to-b from-violet-500/5 via-transparent to-transparent pointer-events-none" />
          <div className="relative max-w-6xl mx-auto flex flex-col items-center text-center">
            <div className="inline-flex items-center gap-2 px-3 py-1 rounded-full border border-zinc-800 bg-zinc-900/50 text-xs text-zinc-400 mb-8">
              <span className="w-1.5 h-1.5 rounded-full bg-emerald-400 animate-pulse" />
              No login required · Results in under 30 seconds
            </div>

            <h1 className="text-4xl md:text-6xl lg:text-7xl font-bold tracking-tight text-zinc-50 max-w-4xl leading-[1.1]">
              Know exactly what&apos;s wrong with any website.
            </h1>

            <p className="mt-6 text-lg md:text-xl text-zinc-400 max-w-2xl leading-relaxed">
              Analyze performance, security, SEO, accessibility, technology stack and AI
              recommendations in under 30 seconds.
            </p>

            <div className="mt-12 w-full flex flex-col items-center">
              <UrlAnalyzer />
              <ScanProgressBar />
            </div>
          </div>
        </section>

        {report && (
          <section className="px-6 pb-24 border-t border-zinc-800/50 pt-16 bg-zinc-950/50">
            <ReportView report={report} />
          </section>
        )}
      </main>

      <footer className="border-t border-zinc-800/50 py-8 px-6">
        <div className="max-w-6xl mx-auto flex flex-col sm:flex-row items-center justify-between gap-4 text-sm text-zinc-600">
          <p>Website Health Score AI — Premium developer tooling</p>
          <p>Built with Go · Next.js · Clean Architecture</p>
        </div>
      </footer>
    </div>
  );
}
