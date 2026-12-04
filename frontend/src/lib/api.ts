import type { ScanProgressEvent, ScanReport } from "@/types/scan";

const API_BASE = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080";

export async function createScan(url: string): Promise<ScanReport> {
  const res = await fetch(`${API_BASE}/api/v1/scan`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ url }),
  });
  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: "Scan failed" }));
    throw new Error(err.error || "Scan failed");
  }
  return res.json();
}

export function streamScan(
  url: string,
  onProgress: (event: ScanProgressEvent) => void,
  onComplete: (report: ScanReport) => void,
  onError: (error: string) => void
): () => void {
  let finished = false;
  const encoded = encodeURIComponent(url);
  const source = new EventSource(`${API_BASE}/api/v1/scan/stream?url=${encoded}`);

  const finish = (report: ScanReport) => {
    if (finished) return;
    finished = true;
    source.close();
    onComplete(report);
  };

  const fail = (message: string) => {
    if (finished) return;
    finished = true;
    source.close();
    onError(message);
  };

  source.addEventListener("progress", (e) => {
    try {
      onProgress(JSON.parse(e.data));
    } catch {
      /* ignore parse errors */
    }
  });

  source.addEventListener("complete", (e) => {
    try {
      finish(JSON.parse(e.data));
    } catch {
      fail("Failed to parse scan results");
    }
  });

  source.addEventListener("error", (e) => {
    if (finished) return;
    if (e instanceof MessageEvent && e.data) {
      try {
        const data = JSON.parse(e.data);
        fail(data.error || "Scan failed");
      } catch {
        fail("Scan failed");
      }
      return;
    }
    // The browser gave up on the stream (e.g. a proxy timeout or an error status).
    // Report it instead of leaving the UI stuck in the scanning state.
    if (source.readyState === EventSource.CLOSED) {
      fail("Lost connection to the scanner. Please try again.");
      return;
    }

    // Fallback to synchronous scan when SSE is unavailable (e.g. CORS/proxy issues)
    createScan(url)
      .then(finish)
      .catch((err: Error) => fail(err.message || "Connection lost during scan"));
  });

  return () => {
    finished = true;
    source.close();
  };
}

export function exportUrl(scanId: string, format: string): string {
  return `${API_BASE}/api/v1/scan/${scanId}/export/${format}`;
}
