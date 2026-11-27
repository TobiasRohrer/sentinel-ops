# sentinel-ops

GitHub webhook ingestion gateway in Go and a work-in-progress automated PR/CI triage pipeline.

Incoming GitHub webhooks hit a Go HTTP service that verifies signatures, filters out duplicate deliveries, and pushes jobs onto a Redis Stream. Next up is a Python worker that consumes from the stream to analyze PRs/CI failures and post comments back to GitHub.

## Status

**Done**
- ✅ **Go HTTP server** (`GET /health`, `POST /webhook`)
- ✅ **GitHub `X-Hub-Signature-256` HMAC-SHA256 verification**
- ✅ **Redis `SET NX` deduplication** on `X-GitHub-Delivery` (24h TTL)
- ✅ **Redis Streams producer** (`XADD` to `sentinel:jobs`)
- ✅ **Graceful shutdown** (`SIGINT`/`SIGTERM`) and `httptest` unit tests

**Planned**
- ⬜ Python worker consuming `sentinel:jobs` (`XREADGROUP`) + Postgres job tracking
- ⬜ LangGraph workflow for PR diff / CI log analysis
- ⬜ Runbook RAG (`pgvector`) and MCP tools
- ⬜ Token budget guardrails, Prometheus/Grafana metrics, and eval suite

## How the gateway works

1. Reads the raw request body (capped at 1 MB) and verifies `X-Hub-Signature-256` against `GITHUB_WEBHOOK_SECRET` using constant-time comparison.
2. Returns `200 OK` immediately for non-`pull_request` events (e.g. `ping`).
3. Checks `delivery:<X-GitHub-Delivery>` in Redis with `SET NX` and a 24-hour TTL. Duplicate deliveries return `200 OK` without enqueueing again.
4. Generates a UUID `job_id`, writes the event metadata (`delivery_id`, `repo`, `pr_number`, `action`, `commit_sha`) to the `sentinel:jobs` stream via `XADD`, and returns `202 Accepted`.

## Running locally

Requires Go 1.23+ and Docker.

1. Start Redis:
   ```bash
   docker run -d --name sentinel-redis -p 6379:6379 redis:7-alpine
   ```

2. Copy `.env.example` to `.env` and set your webhook secret:
   ```env
   GITHUB_WEBHOOK_SECRET=your-secret
   REDIS_ADDR=localhost:6379
   ```

3. Start the gateway from the repo root:
   ```bash
   go run ./cmd/gateway
   ```

4. To test with live GitHub webhooks locally, forward a `smee.io` channel to port 8080:
   ```bash
   npx smee-client --url [https://smee.io/YOUR_CHANNEL](https://smee.io/YOUR_CHANNEL) --target http://localhost:8080/webhook
   ```

## Tests

Handler and signature verification tests use an in-memory fake queue, so Redis does not need to be running:

```bash
go test -v ./...
```
