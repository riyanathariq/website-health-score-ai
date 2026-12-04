# Website Health Score AI

Production-ready AI-powered website analysis tool. Paste any URL and get comprehensive health scores, technology detection, architecture estimation, and actionable recommendations.

## Architecture

```
Browser → Next.js Frontend → Go API (Clean Architecture)
                              ├── Scanner Engine (12 concurrent modules)
                              ├── Score Engine (weighted 0-100)
                              ├── AI Engine (rule-based + optional OpenAI)
                              ├── Redis persistence (optional)
                              └── Export Engine (PDF, Markdown, JSON, CSV)
```



### Design Decisions

- **Clean Architecture**: Domain models are independent of scanners and HTTP handlers. Business logic lives in `internal/service`, scanners in `internal/scanner`.
- **Independent Scanners**: Each scanner implements a common interface, returns structured JSON, and runs concurrently via `errgroup`.
- **SSE Streaming**: Live scan progress via Server-Sent Events for premium UX.
- **No Auth**: Redis-backed or in-memory scan cache with TTL — usable in 5 seconds.
- **Fact-Based AI**: Recommendations from scanner outputs; OpenAI optionally rewrites narrative summaries only.



## Quick Start



### Prerequisites

- Go 1.26+
- Node.js 22+
- Chromium (optional, for Core Web Vitals scanner)
- Redis (optional, for scan persistence)
- Docker (optional)



### Local Development

```bash
# Terminal 1 — Backend (optional Redis + OpenAI)
cd backend
export REDIS_URL=redis://localhost:6379/0   # optional
export OPENAI_API_KEY=sk-...                # optional
go run ./cmd/server

# Terminal 2 — Frontend
cd frontend
cp .env.local.example .env.local
npm run dev
```

Open [http://localhost:3000](http://localhost:3000)

### Docker

```bash
docker compose up --build
```

- Frontend: [http://localhost:3000](http://localhost:3000)
- Backend API: [http://localhost:8080](http://localhost:8080)
- Health: [http://localhost:8080/health](http://localhost:8080/health)



## API Endpoints


| Method | Path                              | Description                       |
| ------ | --------------------------------- | --------------------------------- |
| POST   | `/api/v1/scan`                    | Start scan (sync)                 |
| GET    | `/api/v1/scan/:id`                | Get scan report                   |
| GET    | `/api/v1/scan/stream?url=`        | SSE live scan                     |
| GET    | `/api/v1/scan/:id/export/:format` | Export (pdf, json, markdown, csv) |
| GET    | `/health`                         | Health check                      |




## Scanners

- DNS (DNSSEC, SPF, DMARC, nameservers)
- TLS/SSL (certificate, protocol version)
- Security Headers (CSP, HSTS, X-Frame-Options)
- Cookies (Secure, HttpOnly, SameSite)
- HTTP Version (HTTP/2, HTTP/3 hints)
- Performance (TTFB, compression, caching)
- Broken Links (concurrent HEAD/GET checks, up to 30 links)
- Core Web Vitals (LCP, CLS, FCP, TTFB via headless Chromium)
- SEO (meta tags, sitemap, robots.txt, schema.org)
- Technology Detection (frameworks, CDN, analytics, payments)
- Accessibility (alt text, lang, form labels)
- Infrastructure (hosting, CDN, PWA signals)



## Scores

Weighted categories (0-100 with letter grades):

- Performance (18%), Security (18%), SEO (10%), Accessibility (10%)
- Technology (12%), Infrastructure (8%), Scalability (8%)
- Maintainability (6%), Best Practices (5%), Availability (3%), UX (2%)



## Environment Variables


| Variable                  | Default                 | Description                               |
| ------------------------- | ----------------------- | ----------------------------------------- |
| `PORT`                    | `8080`                  | Backend port                              |
| `CORS_ORIGINS`            | `http://localhost:3000` | Allowed origins                           |
| `SCAN_TIMEOUT`            | `45s`                   | Per-scan timeout                          |
| `NEXT_PUBLIC_API_URL`     | `http://localhost:8080` | Frontend API URL                          |
| `REDIS_URL`               | —                       | Redis connection URL for scan persistence |
| `OPENAI_API_KEY`          | —                       | Enables LLM-enhanced narrative summaries  |
| `OPENAI_MODEL`            | `gpt-4o-mini`           | OpenAI model for summaries                |
| `BROWSER_SCANNER_ENABLED` | `true`                  | Enable Core Web Vitals headless scanner   |
| `CHROME_PATH`             | auto-detect             | Path to Chromium/Chrome binary            |
| `MAX_CONCURRENT_SCANS`    | `2`                     | Scans (each with its own headless browser) allowed at once; extra requests get `503` after 5 s |
| `SCAN_ALLOW_PRIVATE_TARGETS` | `false`              | Allow scanning loopback/private/internal addresses. Local development only; never enable in production |




## Testing

```bash
cd backend && go test ./... -count=1
cd frontend && npm run lint && npm run test:e2e
```



## Project Structure

```
website-health-score-ai/
├── backend/
│   ├── cmd/server/          # Entry point
│   └── internal/
│       ├── domain/          # Models
│       ├── scanner/         # Scanner modules + engine
│       ├── service/         # Score, AI, scan orchestration
│       ├── api/handler/     # HTTP handlers
│       ├── export/          # PDF, CSV, Markdown export
│       └── config/
├── frontend/
│   └── src/
│       ├── app/             # Next.js pages
│       ├── components/      # UI components
│       ├── lib/             # API client
│       └── types/           # TypeScript types
├── docker-compose.yml
└── README.md
```



## License

Riyan Athariq

