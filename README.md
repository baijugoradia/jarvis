# Jarvis Async Agile Collaboration Backend

A Go + MySQL + Ollama backend for an asynchronous team collaboration platform focused on reducing meetings, improving alignment, and automating agile processes across time zones.

## Highlights
- **Voice-first async communication** with support for text/audio/voice/video/screen-share message metadata.
- **Agile workflow automation** endpoints for automated standups, retrospective/planning summaries, and AI-generated poll options.
- **Team feedback tooling** for polls, surveys, and sentiment tracking.
- **Cross-tool integration ingest** for Slack, MS Teams, Jira, Trello, Asana, and GitHub events.
- **Secure + compliant posture** via encrypted message storage (AES-GCM) and audit logging.

## Architecture
- `cmd/server`: Application entrypoint.
- `internal/config`: Environment-driven configuration.
- `internal/db`: MySQL connection and pool tuning.
- `internal/http`: JSON REST API handlers.
- `internal/services/agile`: Domain workflows for standups, retrospectives, poll generation, sentiment, and audit events.
- `internal/services/ollama`: Ollama API client (`/api/generate`).
- `internal/integrations`: Ingest dispatcher for collaboration and work-management systems.
- `migrations`: MySQL schema.

## Environment variables
| Name | Required | Description |
|---|---|---|
| `MYSQL_DSN` | yes | MySQL DSN, e.g. `user:pass@tcp(localhost:3306)/jarvis?parseTime=true` |
| `ENCRYPTION_KEY` | yes | At least 16 chars, used for AES encryption |
| `SERVER_PORT` | no | Defaults to `8080` |
| `OLLAMA_URL` | no | Defaults to `http://localhost:11434` |
| `OLLAMA_MODEL` | no | Defaults to `llama3.1` |
| `AUDIT_LOG_TABLE` | no | Defaults to `audit_logs` |
| `HTTP_CLIENT_TIMEOUT_SECONDS` | no | Defaults to `30` |

## Run
1. Update `.env` with your real endpoints, credentials, and secret keys.
2. Start the server (the runtime auto-loads `.env`).

```bash
go mod tidy
go run ./cmd/server
```

## API surface (v1)
- `GET /healthz`
- `POST /api/v1/messages` (encrypted persistence)
- `POST /api/v1/standups/auto`
- `POST /api/v1/retrospectives/summarize`
- `POST /api/v1/polls/generate-options`
- `POST /api/v1/sentiment/analyze`
- `POST /api/v1/integrations/events`

## Example: Auto standup
```bash
curl -X POST localhost:8080/api/v1/standups/auto \
  -H 'content-type: application/json' \
  -d '{
    "team_id":"platform",
    "members":["alice","bob"],
    "timezone":"UTC+1",
    "prompt":"Sprint 42, focus on incident prevention"
  }'
```
