"use client";

import { Activity, ArrowRight, Globe, Loader2 } from "lucide-react";
import { useCallback } from "react";
import { streamScan } from "@/lib/api";
import { useScanStore } from "@/store/scan-store";
import { cn } from "@/lib/utils";

export function UrlAnalyzer() {
  const { url, scanning, setUrl, setScanning, setProgress, setReport, setError, reset } =
    useScanStore();

  const handleAnalyze = useCallback(() => {
    if (!url.trim() || scanning) return;
    reset();
    setScanning(true);
    setError(null);

    streamScan(
      url.trim(),
      (progress) => setProgress(progress),
      (report) => {
        setReport(report);
        setScanning(false);
        setProgress(null);
      },
      (error) => {
        setError(error);
        setScanning(false);
      }
    );
  }, [url, scanning, reset, setScanning, setProgress, setReport, setError]);

  return (
    <div className="w-full max-w-2xl">
      <div className="relative group">
        <div className="absolute -inset-0.5 bg-gradient-to-r from-violet-600/50 to-cyan-500/50 rounded-2xl blur opacity-40 group-hover:opacity-70 transition duration-500" />
        <div className="relative flex flex-col sm:flex-row gap-3 p-2 bg-zinc-900/90 border border-zinc-800 rounded-2xl backdrop-blur-xl">
          <div className="flex flex-1 items-center gap-3 px-4">
            <Globe className="w-5 h-5 text-zinc-500 shrink-0" />
            <input
              type="url"
              value={url}
              onChange={(e) => setUrl(e.target.value)}
              onKeyDown={(e) => e.key === "Enter" && handleAnalyze()}
              placeholder="https://example.com"
              disabled={scanning}
              className="w-full bg-transparent text-zinc-100 placeholder:text-zinc-600 outline-none text-lg py-3"
            />
          </div>
          <button
            onClick={handleAnalyze}
            disabled={scanning || !url.trim()}
            className={cn(
              "flex items-center justify-center gap-2 px-8 py-4 rounded-xl font-semibold text-sm transition-all",
              "bg-white text-zinc-950 hover:bg-zinc-100 disabled:opacity-50 disabled:cursor-not-allowed",
              scanning && "min-w-[160px]"
            )}
          >
            {scanning ? (
              <>
                <Loader2 className="w-4 h-4 animate-spin" />
                Scanning...
              </>
            ) : (
              <>
                Analyze
                <ArrowRight className="w-4 h-4" />
              </>
            )}
          </button>
        </div>
      </div>
    </div>
  );
}

export function ScanProgressBar() {
  const { scanning, progress, error } = useScanStore();

  if (error) {
    return (
      <div className="mt-6 w-full max-w-2xl rounded-xl border border-red-500/30 bg-red-500/10 px-4 py-3 text-red-300 text-sm">
        {error}
      </div>
    );
  }

  if (!scanning && !progress) return null;

  const pct = progress?.progress ?? 0;

  return (
    <div className="mt-8 w-full max-w-2xl animate-in fade-in slide-in-from-bottom-4 duration-500">
      <div className="flex items-center gap-3 mb-3">
        <Activity className="w-4 h-4 text-violet-400 animate-pulse" />
        <span className="text-sm text-zinc-400">{progress?.stage || "Starting scan..."}</span>
      </div>
      <div className="h-1.5 bg-zinc-800 rounded-full overflow-hidden">
        <div
          className="h-full bg-gradient-to-r from-violet-500 to-cyan-400 transition-all duration-300 ease-out rounded-full"
          style={{ width: `${Math.min(pct, 100)}%` }}
        />
      </div>
      <p className="mt-2 text-xs text-zinc-600">{progress?.message}</p>
    </div>
  );
}
