"use client";

import type { ScanReport } from "@/types/scan";
import { cn, scoreBg, scoreColor, starsFromScore } from "@/lib/utils";

export function ScoreHero({ report }: { report: ScanReport }) {
  const score = report.overallScore.score;
  const grade = report.overallScore.grade;

  return (
    <section
      className={cn(
        "relative overflow-hidden rounded-3xl border border-zinc-800 p-8 md:p-12",
        "bg-gradient-to-br",
        scoreBg(score)
      )}
    >
      <div className="absolute top-0 right-0 w-64 h-64 bg-violet-500/10 rounded-full blur-3xl" />
      <div className="relative flex flex-col md:flex-row md:items-end md:justify-between gap-8">
        <div>
          <p className="text-sm font-medium text-zinc-500 uppercase tracking-widest mb-2">
            Overall Website Score
          </p>
          <div className="flex items-baseline gap-4">
            <span className={cn("text-7xl md:text-8xl font-bold tabular-nums", scoreColor(score))}>
              {score}
            </span>
            <span className="text-3xl text-zinc-500">/ 100</span>
          </div>
          <div className="mt-4 flex items-center gap-4">
            <span className="px-4 py-1.5 rounded-full bg-zinc-900/80 border border-zinc-700 text-lg font-semibold">
              Grade {grade}
            </span>
            <span className="text-amber-400 text-lg tracking-wider">{starsFromScore(score)}</span>
          </div>
          <p className="mt-6 text-zinc-400 max-w-xl leading-relaxed">
            {report.overallScore.explanation}
          </p>
        </div>
        <div className="text-right">
          <p className="text-xs text-zinc-600 uppercase tracking-wider">Analyzed URL</p>
          <p className="text-sm text-zinc-300 font-mono mt-1 break-all max-w-xs ml-auto">
            {report.normalizedUrl}
          </p>
          <p className="text-xs text-zinc-600 mt-4">
            Completed in {(report.durationMs / 1000).toFixed(1)}s
          </p>
        </div>
      </div>
    </section>
  );
}
