"use client";

import type { ScanReport } from "@/types/scan";
import { cn, scoreColor } from "@/lib/utils";

export function CoreWebVitals({ report }: { report: ScanReport }) {
  const vitals = report.serverInfo?.coreWebVitals as Record<string, unknown> | undefined;
  if (!vitals || vitals.skipped) return null;

  const metrics = [
    { key: "lcp", label: "LCP", unit: "ms", good: 2500, poor: 4000 },
    { key: "cls", label: "CLS", unit: "", good: 0.1, poor: 0.25 },
    { key: "fcp", label: "FCP", unit: "ms", good: 1800, poor: 3000 },
    { key: "ttfb", label: "TTFB", unit: "ms", good: 800, poor: 1800 },
  ];

  const ratings = (vitals.ratings as Record<string, string>) || {};

  return (
    <section className="rounded-2xl border border-zinc-800 bg-zinc-900/50 p-6">
      <h2 className="text-xl font-semibold text-zinc-100 mb-1">Core Web Vitals</h2>
      <p className="text-sm text-zinc-500 mb-4">Measured via headless Chromium browser</p>
      <div className="grid grid-cols-2 md:grid-cols-4 gap-3">
        {metrics.map(({ key, label, unit }) => {
          const value = vitals[key];
          if (value == null) return null;
          const rating = ratings[key] || "unknown";
          return (
            <div key={key} className="rounded-xl border border-zinc-800 bg-zinc-950/50 p-4">
              <p className="text-xs text-zinc-500 uppercase tracking-wider">{label}</p>
              <p className="text-2xl font-bold text-zinc-200 mt-1">
                {String(value)}
                {unit && <span className="text-sm text-zinc-600 ml-1">{unit}</span>}
              </p>
              <span
                className={cn(
                  "inline-block mt-2 text-xs px-2 py-0.5 rounded-full capitalize",
                  rating === "good" && "bg-emerald-500/20 text-emerald-300",
                  rating === "needs-improvement" && "bg-yellow-500/20 text-yellow-300",
                  rating === "poor" && "bg-red-500/20 text-red-300",
                  rating === "unknown" && "bg-zinc-800 text-zinc-500"
                )}
              >
                {rating.replace("-", " ")}
              </span>
            </div>
          );
        })}
      </div>
    </section>
  );
}
