"use client";

import type { ScanReport } from "@/types/scan";
import { cn, severityColor } from "@/lib/utils";

const severityOrder = { critical: 0, high: 1, medium: 2, low: 3 };

export function IssuesList({ report }: { report: ScanReport }) {
  const sorted = [...report.issues].sort(
    (a, b) => severityOrder[a.severity] - severityOrder[b.severity]
  );

  const groups = {
    critical: sorted.filter((i) => i.severity === "critical"),
    high: sorted.filter((i) => i.severity === "high"),
    medium: sorted.filter((i) => i.severity === "medium"),
    low: sorted.filter((i) => i.severity === "low"),
  };

  return (
    <section className="rounded-2xl border border-zinc-800 bg-zinc-900/50 p-6">
      <h2 className="text-xl font-semibold text-zinc-100 mb-2">Issues</h2>
      <p className="text-sm text-zinc-500 mb-6">{sorted.length} issues detected</p>

      {sorted.length === 0 ? (
        <p className="text-zinc-500 text-center py-8">No issues detected. Excellent work!</p>
      ) : (
        <div className="space-y-6">
          {(["critical", "high", "medium", "low"] as const).map(
            (sev) =>
              groups[sev].length > 0 && (
                <div key={sev}>
                  <h3 className="text-sm font-medium text-zinc-400 uppercase tracking-wider mb-3 capitalize">
                    {sev} ({groups[sev].length})
                  </h3>
                  <div className="space-y-3">
                    {groups[sev].map((issue) => (
                      <IssueCard key={issue.id} issue={issue} />
                    ))}
                  </div>
                </div>
              )
          )}
        </div>
      )}
    </section>
  );
}

function IssueCard({ issue }: { issue: ScanReport["issues"][0] }) {
  return (
    <details className="group rounded-xl border border-zinc-800 bg-zinc-950/50 overflow-hidden">
      <summary className="flex items-center gap-3 p-4 cursor-pointer hover:bg-zinc-900/50 transition-colors list-none">
        <span
          className={cn(
            "text-xs px-2 py-1 rounded-md border uppercase font-medium shrink-0",
            severityColor(issue.severity)
          )}
        >
          {issue.severity}
        </span>
        <span className="font-medium text-zinc-200 flex-1">{issue.title}</span>
        <span className="text-xs text-zinc-600 shrink-0">{issue.estimatedFixTime}</span>
      </summary>
      <div className="px-4 pb-4 pt-0 space-y-3 border-t border-zinc-800/50">
        <p className="text-sm text-zinc-400 pt-3">{issue.description}</p>
        <div className="grid md:grid-cols-2 gap-3 text-sm">
          <InfoBlock label="Why it matters" value={issue.whyItMatters} />
          <InfoBlock label="Business impact" value={issue.businessImpact} />
          <InfoBlock label="Developer impact" value={issue.developerImpact} />
          <InfoBlock label="Difficulty" value={`${issue.difficulty} · +${issue.expectedScoreImprovement} pts potential`} />
        </div>
        {issue.exampleFix && (
          <pre className="text-xs bg-zinc-900 border border-zinc-800 rounded-lg p-3 overflow-x-auto text-emerald-300/90 font-mono">
            {issue.exampleFix}
          </pre>
        )}
      </div>
    </details>
  );
}

function InfoBlock({ label, value }: { label: string; value: string }) {
  return (
    <div>
      <p className="text-xs text-zinc-600 uppercase tracking-wider mb-1">{label}</p>
      <p className="text-zinc-400">{value}</p>
    </div>
  );
}
