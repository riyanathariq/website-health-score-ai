"use client";

import { ExternalLink } from "lucide-react";
import type { ScanReport } from "@/types/scan";
import { cn, scoreColor, starsFromScore } from "@/lib/utils";

export function TechnologyStack({ report }: { report: ScanReport }) {
  const ts = report.technologyScore;

  return (
    <section className="rounded-2xl border border-zinc-800 bg-zinc-900/50 p-6">
      <div className="flex flex-col md:flex-row md:items-start md:justify-between gap-4 mb-6">
        <div>
          <h2 className="text-xl font-semibold text-zinc-100">Technology Stack</h2>
          <p className="text-sm text-zinc-500 mt-1">
            Detected with confidence scoring — never fabricated
          </p>
        </div>
        <div className="text-right">
          <span className={cn("text-4xl font-bold", scoreColor(ts.score))}>{ts.score}</span>
          <span className="text-zinc-600"> / 100</span>
          <p className="text-amber-400 text-sm mt-1">{starsFromScore(ts.score)}</p>
          <p className="text-sm text-zinc-400">Grade {ts.grade}</p>
        </div>
      </div>

      <div className="grid md:grid-cols-2 gap-6 mb-6">
        <div>
          <h3 className="text-sm font-medium text-emerald-400 mb-2">Strengths</h3>
          <ul className="space-y-1.5">
            {ts.strengths.map((s) => (
              <li key={s} className="text-sm text-zinc-400 flex gap-2">
                <span className="text-emerald-500">✓</span> {s}
              </li>
            ))}
          </ul>
        </div>
        <div>
          <h3 className="text-sm font-medium text-amber-400 mb-2">Weaknesses</h3>
          <ul className="space-y-1.5">
            {ts.weaknesses.map((w) => (
              <li key={w} className="text-sm text-zinc-400 flex gap-2">
                <span className="text-amber-500">⚠</span> {w}
              </li>
            ))}
          </ul>
        </div>
      </div>

      <div className="grid gap-3">
        {report.technologies.map((tech) => (
          <div
            key={`${tech.name}-${tech.category}`}
            className="flex flex-col sm:flex-row sm:items-center justify-between gap-3 p-4 rounded-xl border border-zinc-800 bg-zinc-950/50"
          >
            <div className="flex-1">
              <div className="flex items-center gap-3 flex-wrap">
                <span className="font-medium text-zinc-200">{tech.name}</span>
                {tech.version && (
                  <span className="text-xs text-zinc-600 font-mono">v{tech.version}</span>
                )}
                <span className="text-xs px-2 py-0.5 rounded-full bg-zinc-800 text-zinc-400">
                  {tech.category}
                </span>
              </div>
              <p className="text-sm text-zinc-500 mt-1">{tech.description}</p>
            </div>
            <div className="flex items-center gap-4 shrink-0">
              <div className="text-right">
                <p className="text-lg font-semibold text-zinc-300">{tech.confidence}%</p>
                <p className="text-xs text-zinc-600">{tech.confidenceLabel}</p>
              </div>
              {tech.documentationUrl && (
                <a
                  href={tech.documentationUrl}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="p-2 rounded-lg hover:bg-zinc-800 text-zinc-500 hover:text-zinc-300 transition-colors"
                >
                  <ExternalLink className="w-4 h-4" />
                </a>
              )}
            </div>
          </div>
        ))}
        {report.technologies.length === 0 && (
          <p className="text-sm text-zinc-500 text-center py-8">
            No technologies detected with sufficient confidence.
          </p>
        )}
      </div>
    </section>
  );
}
