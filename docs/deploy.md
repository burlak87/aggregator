# Production Deploy Checklist

## Required environment

- `ENV=production`
- `JWT_SECRET` — long random value, not the development default
- `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB`
- `APP_PORT`
- `CORS_ORIGINS` — production frontend origins
- `FRONTEND_URL` — HTTPS frontend URL
- `OAUTH_REDIRECT_BASE` — HTTPS backend URL

## Product integrations

- AI: set at least one of `GEMINI_API_KEY` or `GROQ_API_KEY`
- Telegram: set `TELEGRAM_BOT_TOKEN` for bot, alerts and Mini App auth
- Email alerts: set `SMTP_HOST`, `SMTP_PORT`, `SMTP_USER`, `SMTP_PASSWORD`, `SMTP_FROM`
- Payments: set `YOOMONEY_NOTIFICATION_SECRET`, `YOOMONEY_ADMIN_TOKEN`, optional `YOOMONEY_TIERS`

## Start

```bash
docker compose up -d --build
```

Compose starts services in this order:

1. `postgres` and `redis`
2. `migrate` applies database migrations from `migrations/`
3. `app` starts after migrations complete

## Verify

```bash
curl -fsS http://localhost:${APP_PORT:-8080}/health
curl -fsS http://localhost:${APP_PORT:-8080}/ready
docker compose ps
docker compose logs --tail=200 app
```

`/health` is a simple liveness check. `/ready` checks Postgres, Redis and production configuration. In production, missing critical settings return HTTP 503.

## CI

GitHub Actions runs:

- `go test ./...`
- `npm run build`
- `SITE_URL=https://offerpilot.example npm run build:prerender`
- Docker image build
