"use client";

import { ArrowDown } from "lucide-react";
import type { ScanReport } from "@/types/scan";

export function ArchitectureDiagram({ report }: { report: ScanReport }) {
  const { architecture } = report;
  const ordered = topologicalSort(architecture.nodes, architecture.edges);

  return (
    <section className="rounded-2xl border border-zinc-800 bg-zinc-900/50 p-6">
      <div className="flex items-start justify-between gap-4 mb-6">
        <div>
          <h2 className="text-xl font-semibold text-zinc-100">Architecture Estimate</h2>
          <p className="text-sm text-amber-400/80 mt-1">
            Estimated — inferred from headers, HTML, and DNS fingerprints
          </p>
        </div>
      </div>

      <div className="flex flex-col items-center gap-2 py-4">
        {ordered.map((node, i) => (
          <div key={node.id} className="flex flex-col items-center w-full max-w-md">
            <div
              className={`w-full px-6 py-4 rounded-xl border text-center ${
                node.estimated
                  ? "border-violet-500/30 bg-violet-500/10 text-violet-200"
                  : "border-zinc-700 bg-zinc-800/50 text-zinc-200"
              }`}
            >
              <p className="font-medium">{node.label}</p>
              <p className="text-xs text-zinc-500 mt-1 capitalize">{node.layer}</p>
            </div>
            {i < ordered.length - 1 && (
              <ArrowDown className="w-5 h-5 text-zinc-600 my-1" />
            )}
          </div>
        ))}
      </div>

      <p className="text-sm text-zinc-500 mt-4 leading-relaxed border-t border-zinc-800 pt-4">
        {architecture.summary}
      </p>
    </section>
  );
}

function topologicalSort(
  nodes: ScanReport["architecture"]["nodes"],
  edges: ScanReport["architecture"]["edges"]
) {
  if (nodes.length === 0) return nodes;
  const order: typeof nodes = [];
  const visited = new Set<string>();
  const start = nodes.find((n) => n.id === "browser") || nodes[0];

  function walk(id: string) {
    if (visited.has(id)) return;
    visited.add(id);
    const node = nodes.find((n) => n.id === id);
    if (node) order.push(node);
    edges.filter((e) => e.from === id).forEach((e) => walk(e.to));
  }

  walk(start.id);
  nodes.forEach((n) => {
    if (!visited.has(n.id)) order.push(n);
  });
  return order;
}
