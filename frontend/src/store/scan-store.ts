"use client";

import { create } from "zustand";
import type { ScanProgressEvent, ScanReport } from "@/types/scan";

interface ScanState {
  url: string;
  scanning: boolean;
  progress: ScanProgressEvent | null;
  report: ScanReport | null;
  error: string | null;
  setUrl: (url: string) => void;
  setScanning: (scanning: boolean) => void;
  setProgress: (progress: ScanProgressEvent | null) => void;
  setReport: (report: ScanReport | null) => void;
  setError: (error: string | null) => void;
  reset: () => void;
}

export const useScanStore = create<ScanState>((set) => ({
  url: "",
  scanning: false,
  progress: null,
  report: null,
  error: null,
  setUrl: (url) => set({ url }),
  setScanning: (scanning) => set({ scanning }),
  setProgress: (progress) => set({ progress }),
  setReport: (report) => set({ report }),
  setError: (error) => set({ error }),
  reset: () =>
    set({ scanning: false, progress: null, report: null, error: null }),
}));
