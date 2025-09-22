# PenTest Backend (Go + Fiber v3)

AI-powered penetration testing backend providing scan orchestration via Dockerized Kali Linux tools and WorkOS AuthKit–authenticated REST API. The AI penetration testing agent runs inside Kali via Codex CLI (Full‑Access mode) and requires no API keys in the backend.

## Endpoints

- `GET /api/health` – Health check
- `POST /api/scan` – Start a scan `{ target: "example.com" }` (requires Bearer token)
- `GET /api/scan/:id/status` – Scan status (requires auth)
- `GET /api/scan/:id/results` – Scan results/report (requires auth)
- `GET /api/scan/:id/report?format=html|pdf|json` – Export report (requires auth)

## Quick Start

1. Copy `.env.example` to `.env` and set values.
2. Build the custom Kali image for scans:

```bash
cd backend
docker compose build kali
```

3. Init Go modules and run the API:

```bash
cd backend
go mod tidy
go run ./cmd/api
```

Backend listens on `http://localhost:8080` by default.

### Using the Custom Kali Image

- The backend uses the image specified by `KALI_IMAGE` (default: `mailshieldai/kali-pt:latest`).
- You can override it in your environment or `.env` file:

```bash
export KALI_IMAGE=mailshieldai/kali-pt:latest
```

See `backend/docker/kali/README.md` for details and usage examples.

### Reports

- The API can render an HTML report and, if a converter (`wkhtmltopdf` or Chromium) is present in the container/host, a PDF. Use:
  - `GET /api/scan/:id/report?format=html` (default) or `format=pdf`.
  - `format=json` returns the raw JSON with CVSS estimates per finding.

## Auth (WorkOS AuthKit)

Set the following env vars (see `.env.example`):

- `WORKOS_CLIENT_ID` – your WorkOS client ID
- `WORKOS_API_KEY` – (frontend AuthKit) API key
- `WORKOS_COOKIE_PASSWORD` – 32+ chars, protects AuthKit cookies
- `NEXT_PUBLIC_WORKOS_REDIRECT_URI` – e.g. `http://localhost:3001/callback`

Backend JWT validation (defaults provided where possible):

- `WORKOS_JWKS_URL` – defaults to `https://api.workos.com/sso/jwks/${WORKOS_CLIENT_ID}`
- `WORKOS_ISSUER` – defaults to `https://api.workos.com/`
- `WORKOS_AUDIENCE` – defaults to `WORKOS_CLIENT_ID`
- `AUTH_DISABLED=true` – optional, only for local dev to bypass auth

## AI Agent (Codex CLI)

The backend launches Codex CLI inside the Kali container with a system prompt and the target domain. Codex autonomously performs reconnaissance and analysis using Kali tools and produces a final markdown report that is surfaced in the API results. No OpenAI API keys are used by the backend.

## Notes

- The service creates a short‑lived Kali container per scan using the prebuilt image, runs tools, collects outputs, parses, and returns a consolidated report.
- Storage is in-memory; consider plugging a persistent store for production.
