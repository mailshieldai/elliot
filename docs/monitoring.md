# Monitoring & Observability

This project ships a production-ready monitoring stack based on Prometheus, Grafana, and optional Loki/Promtail for logs.

## What’s Included

- Prometheus metrics exposed by API (`/metrics`) and worker (`:9091/metrics`)
- Structured JSON logging using `zerolog` with correlation IDs (`X-Request-ID`)
- Grafana dashboards (provisioned automatically):
  - System Overview
  - Scan Performance
  - Queue Metrics
  - Error Tracking
- Alerting rules (Prometheus):
  - High queue depth (>100)
  - Failed scan rate >10%
  - API error rate >5%
  - Container creation failures
  - Long-running scans (>10 min at p95)

## Run the Stack

1. Bring up the core app (API, worker, redis, etc.):

   ```bash
   docker compose up -d --build
   ```

2. Start monitoring services:

   ```bash
   docker compose up -d prometheus grafana redis-exporter
   ```

3. (Optional) Start Loki + Promtail for log aggregation:

   ```bash
   docker compose -f docker-compose.monitoring.yml up -d loki promtail grafana
   ```

## Endpoints

- API metrics: `http://localhost:8080/metrics`
- API health:
  - Liveness: `GET /api/health/live`
  - Readiness: `GET /api/health/ready`
- Worker metrics: `http://localhost:9091/metrics`
- Prometheus: `http://localhost:9090`
- Grafana: `http://localhost:3001` (admin/admin by default)

## Prometheus Scrapes

Defined in `docker/monitoring/prometheus/prometheus.yml`:

- `backend:8080/metrics`
- `worker:9091/metrics`
- `redis-exporter:9121/metrics`

## Metrics Catalog (selected)

- `elliot_api_request_duration_seconds{method,route,status}` – HTTP latency
- `elliot_api_requests_total{method,route,status}` – HTTP counts
- `elliot_scan_duration_seconds{status}` – Scan durations
- `elliot_scan_total{status}` – Total scans by status
- `elliot_queue_depth{priority}` – Queue depth per priority
- `elliot_orchestrator_active_containers` – Active Kali containers
- `elliot_errors_total{type}` – Error counters by type

## Tuning

- Override metrics ports via `METRICS_ADDR` env if needed (worker default `:9091`).
- Adjust scrape/eval intervals and alert thresholds in Prometheus config.
- Update Grafana admin password via `GF_SECURITY_ADMIN_PASSWORD`.

## Notes

- Never expose `/metrics` publicly without authentication in production. Place behind a trusted network or a reverse-proxy with auth.
- Loki/Promtail are optional and not required for dashboards.

