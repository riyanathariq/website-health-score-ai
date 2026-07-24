"use client";

import type { ScanReport } from "@/types/scan";
import { ScoreHero } from "./score-hero";
import { ScoreCards } from "./score-cards";
import { ScoreRadar } from "./score-radar";
import { TechnologyStack } from "./technology-stack";
import { ArchitectureDiagram } from "./architecture-diagram";
import { IssuesList } from "./issues-list";
import { Recommendations } from "./recommendations";
import { ExportButtons } from "./export-buttons";
import { CoreWebVitals } from "./core-web-vitals";

export function ReportView({ report }: { report: ScanReport }) {
  return (
    <div className="w-full max-w-6xl mx-auto space-y-8 animate-in fade-in slide-in-from-bottom-8 duration-700">
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
        <h2 className="text-2xl font-semibold text-zinc-100">Analysis Report</h2>
        <ExportButtons report={report} />
      </div>

      <ScoreHero report={report} />

      <CoreWebVitals report={report} />

      <div className="grid lg:grid-cols-2 gap-6">
        <ScoreRadar report={report} />
        <ServerInfo report={report} />
      </div>

      <ScoreCards report={report} />
      <TechnologyStack report={report} />
      <ArchitectureDiagram report={report} />
      <IssuesList report={report} />
      <Recommendations report={report} />
    </div>
  );
}

function ServerInfo({ report }: { report: ScanReport }) {
  const info = report.serverInfo;
  return (
    <section className="rounded-2xl border border-zinc-800 bg-zinc-900/50 p-6">
      <h2 className="text-xl font-semibold text-zinc-100 mb-4">Server Information</h2>
      <dl className="space-y-3">
        {Object.entries(info).map(([key, value]) => (
          <div key={key} className="flex justify-between gap-4 text-sm border-b border-zinc-800/50 pb-2">
            <dt className="text-zinc-500 capitalize">{key.replace(/([A-Z])/g, " $1")}</dt>
            <dd className="text-zinc-300 font-mono text-right truncate max-w-[60%]">
              {typeof value === "object" ? JSON.stringify(value) : String(value ?? "—")}
            </dd>
          </div>
        ))}
      </dl>
    </section>
  );
}
