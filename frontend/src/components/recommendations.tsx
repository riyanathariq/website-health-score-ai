"use client";

import type { ScanReport } from "@/types/scan";

export function Recommendations({ report }: { report: ScanReport }) {
  const rec = report.recommendations;

  return (
    <section className="space-y-6">
      <div className="rounded-2xl border border-zinc-800 bg-zinc-900/50 p-6">
        <div className="flex items-center gap-2 mb-4">
          <h2 className="text-xl font-semibold text-zinc-100">AI Recommendations</h2>
          {rec.llmEnhanced && (
            <span className="text-xs px-2 py-0.5 rounded-full bg-violet-500/20 text-violet-300 border border-violet-500/30">
              LLM Enhanced
            </span>
          )}
        </div>
        <p className="text-zinc-400 leading-relaxed">{rec.executiveSummary}</p>
      </div>

      <div className="grid md:grid-cols-2 gap-4">
        <RecCard title="Engineering Summary" content={rec.engineeringSummary} />
        <RecCard title="Business Summary" content={rec.businessSummary} />
      </div>

      <div className="grid md:grid-cols-2 gap-6">
        <ListCard title="Quick Wins" items={rec.quickWins} accent="emerald" />
        <ListCard title="Top Issues" items={rec.topIssues.slice(0, 5)} accent="amber" />
      </div>

      <div className="grid md:grid-cols-2 gap-6">
        <ListCard title="Developer Action Plan" items={rec.developerActionPlan} accent="violet" />
        <ListCard title="Business Action Plan" items={rec.businessActionPlan} accent="cyan" />
      </div>

      {rec.codeSnippets && rec.codeSnippets.length > 0 && (
        <div className="rounded-2xl border border-zinc-800 bg-zinc-900/50 p-6">
          <h3 className="text-lg font-semibold text-zinc-100 mb-4">Code Snippets</h3>
          <div className="space-y-4">
            {rec.codeSnippets.map((snippet) => (
              <div key={snippet.title}>
                <p className="text-sm font-medium text-zinc-300">{snippet.title}</p>
                <p className="text-xs text-zinc-600 mb-2">{snippet.description}</p>
                <pre className="text-xs bg-zinc-950 border border-zinc-800 rounded-lg p-4 overflow-x-auto text-emerald-300/90 font-mono">
                  {snippet.code}
                </pre>
              </div>
            ))}
          </div>
        </div>
      )}

      <div className="grid md:grid-cols-3 gap-4 text-sm">
        <MetricCard label="Business Impact" value={rec.estimatedBusinessImpact} />
        <MetricCard label="Engineering Effort" value={rec.estimatedEngineeringEffort} />
        <MetricCard
          label="Priority"
          value={Object.entries(rec.priorityMatrix)
            .slice(0, 2)
            .map(([k, v]) => `${k}: ${v}`)
            .join(" · ")}
        />
      </div>
    </section>
  );
}

function RecCard({ title, content }: { title: string; content: string }) {
  return (
    <div className="rounded-2xl border border-zinc-800 bg-zinc-900/50 p-5">
      <h3 className="text-sm font-medium text-zinc-400 uppercase tracking-wider mb-2">{title}</h3>
      <p className="text-sm text-zinc-400 leading-relaxed">{content}</p>
    </div>
  );
}

function ListCard({
  title,
  items,
  accent,
}: {
  title: string;
  items: string[];
  accent: string;
}) {
  const dotColor =
    accent === "emerald"
      ? "bg-emerald-500"
      : accent === "amber"
        ? "bg-amber-500"
        : accent === "violet"
          ? "bg-violet-500"
          : "bg-cyan-500";

  return (
    <div className="rounded-2xl border border-zinc-800 bg-zinc-900/50 p-5">
      <h3 className="text-sm font-medium text-zinc-400 uppercase tracking-wider mb-3">{title}</h3>
      <ul className="space-y-2">
        {items.map((item, i) => (
          <li key={i} className="text-sm text-zinc-400 flex gap-2">
            <span className={`w-1.5 h-1.5 rounded-full ${dotColor} mt-2 shrink-0`} />
            {item}
          </li>
        ))}
        {items.length === 0 && <li className="text-sm text-zinc-600">None identified</li>}
      </ul>
    </div>
  );
}

function MetricCard({ label, value }: { label: string; value: string }) {
  return (
    <div className="rounded-xl border border-zinc-800 bg-zinc-950/50 p-4">
      <p className="text-xs text-zinc-600 uppercase tracking-wider mb-1">{label}</p>
      <p className="text-sm text-zinc-400">{value}</p>
    </div>
  );
}
