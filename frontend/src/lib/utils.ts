import { clsx, type ClassValue } from "clsx";
import { twMerge } from "tailwind-merge";

export function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs));
}

export function scoreColor(score: number): string {
  if (score >= 90) return "text-emerald-400";
  if (score >= 80) return "text-green-400";
  if (score >= 70) return "text-yellow-400";
  if (score >= 60) return "text-orange-400";
  return "text-red-400";
}

export function scoreBg(score: number): string {
  if (score >= 90) return "from-emerald-500/20 to-emerald-600/5";
  if (score >= 80) return "from-green-500/20 to-green-600/5";
  if (score >= 70) return "from-yellow-500/20 to-yellow-600/5";
  if (score >= 60) return "from-orange-500/20 to-orange-600/5";
  return "from-red-500/20 to-red-600/5";
}

export function severityColor(severity: string): string {
  switch (severity) {
    case "critical":
      return "bg-red-500/20 text-red-300 border-red-500/30";
    case "high":
      return "bg-orange-500/20 text-orange-300 border-orange-500/30";
    case "medium":
      return "bg-yellow-500/20 text-yellow-300 border-yellow-500/30";
    default:
      return "bg-zinc-500/20 text-zinc-300 border-zinc-500/30";
  }
}

export function formatLabel(key: string): string {
  return key
    .replace(/([A-Z])/g, " $1")
    .replace(/^./, (s) => s.toUpperCase())
    .trim();
}

export function starsFromScore(score: number): string {
  const filled = Math.round(score / 20);
  return "★".repeat(filled) + "☆".repeat(5 - filled);
}
