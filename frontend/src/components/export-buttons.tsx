"use client";

import { Download, FileJson, FileText, Table } from "lucide-react";
import type { ScanReport } from "@/types/scan";
import { exportUrl } from "@/lib/api";

export function ExportButtons({ report }: { report: ScanReport }) {
  const formats = [
    { id: "pdf", label: "PDF", icon: Download },
    { id: "markdown", label: "Markdown", icon: FileText },
    { id: "json", label: "JSON", icon: FileJson },
    { id: "csv", label: "CSV", icon: Table },
  ];

  return (
    <div className="flex flex-wrap gap-2">
      {formats.map(({ id, label, icon: Icon }) => (
        <a
          key={id}
          href={exportUrl(report.id, id)}
          target="_blank"
          rel="noopener noreferrer"
          className="inline-flex items-center gap-2 px-4 py-2 rounded-xl border border-zinc-700 bg-zinc-900/50 text-sm text-zinc-300 hover:bg-zinc-800 hover:border-zinc-600 transition-colors"
        >
          <Icon className="w-4 h-4" />
          Export {label}
        </a>
      ))}
    </div>
  );
}
