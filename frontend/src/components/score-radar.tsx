"use client";

import {
  PolarAngleAxis,
  PolarGrid,
  PolarRadiusAxis,
  Radar,
  RadarChart,
  ResponsiveContainer,
} from "recharts";
import type { ScanReport } from "@/types/scan";
import { formatLabel } from "@/lib/utils";

export function ScoreRadar({ report }: { report: ScanReport }) {
  const data = Object.entries(report.scores)
    .slice(0, 8)
    .map(([key, detail]) => ({
      category: formatLabel(key),
      score: detail.score,
    }));

  return (
    <section className="rounded-2xl border border-zinc-800 bg-zinc-900/50 p-6">
      <h2 className="text-xl font-semibold text-zinc-100 mb-4">Health Radar</h2>
      <div className="h-80">
        <ResponsiveContainer width="100%" height="100%">
          <RadarChart data={data}>
            <PolarGrid stroke="#3f3f46" />
            <PolarAngleAxis dataKey="category" tick={{ fill: "#a1a1aa", fontSize: 11 }} />
            <PolarRadiusAxis angle={30} domain={[0, 100]} tick={{ fill: "#71717a", fontSize: 10 }} />
            <Radar
              name="Score"
              dataKey="score"
              stroke="#8b5cf6"
              fill="#8b5cf6"
              fillOpacity={0.3}
            />
          </RadarChart>
        </ResponsiveContainer>
      </div>
    </section>
  );
}
