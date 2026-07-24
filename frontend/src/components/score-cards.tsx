"use client";

import type { ScanReport } from "@/types/scan";
import { cn, formatLabel, scoreColor } from "@/lib/utils";

export function ScoreCards({ report }: { report: ScanReport }) {
  const entries = Object.entries(report.scores);

  return (
    <section>
      <h2 className="text-xl font-semibold text-zinc-100 mb-4">Score Breakdown</h2>
      <div className="grid grid-cols-2 md:grid-cols-3 lg:grid-cols-4 gap-3">
        {entries.map(([key, detail]) => (
          <div
            key={key}
            className="group rounded-2xl border border-zinc-800 bg-zinc-900/50 p-4 hover:border-zinc-700 transition-colors"
          >
            <p className="text-xs text-zinc-500 uppercase tracking-wider mb-2">
              {formatLabel(key)}
            </p>
            <div className="flex items-baseline gap-2">
              <span className={cn("text-3xl font-bold tabular-nums", scoreColor(detail.score))}>
                {detail.score}
              </span>
              <span className="text-sm text-zinc-600">{detail.grade}</span>
            </div>
            <p className="mt-2 text-xs text-zinc-600 line-clamp-2">{detail.explanation}</p>
          </div>
        ))}
      </div>
    </section>
  );
}
