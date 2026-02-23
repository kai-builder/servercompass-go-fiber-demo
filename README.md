# Server Compass Go Fiber Demo

> A production-ready Go Fiber application template for self-hosting with [Server Compass](https://servercompass.app/)

A minimal Fiber application that surfaces public environment variables with safe defaults while keeping private values on the server.

## Features

- Shows public environment variables with fallback to `Not set` when missing
- JSON endpoint at `/api/env` returning the same public values
- Health check at `/health` for container orchestration
- Private environment variables stay server-side and are not exposed to the browser

## Quick Start

1. Install Go 1.23+.
2. Copy `.env.example` to `.env` and adjust values:
   ```bash
   cp .env.example .env
   ```
3. Start the server:
   ```bash
   go run main.go
   ```
4. Visit `http://localhost:8080` for the UI or `http://localhost:8080/api/env` for JSON.

## Environment Variables

Public (shown in UI/API):

| Variable      | Description              |
|---------------|--------------------------|
| `APP_NAME`    | Application display name |
| `API_URL`     | Server Compass API URL   |
| `ENVIRONMENT` | Deployment environment   |
| `VERSION`     | Application version      |

Private (server-only, never exposed to browser):

| Variable         | Description               |
|------------------|---------------------------|
| `DATABASE_URL`   | PostgreSQL connection URL |
| `API_SECRET_KEY` | Backend secret key        |

Unset variables render as `Not set` so you can see what is missing during development.

## Docker

```bash
# Build
docker build -t servercompass-go-fiber-demo .

# Run with env file
docker run -p 8080:8080 --env-file .env.example servercompass-go-fiber-demo
```

The multi-stage Dockerfile produces a minimal Alpine image (~15 MB) with a static binary - no Go runtime needed at runtime.

## Deploy to Your VPS

Deploy this Go Fiber application to any VPS in minutes with [Server Compass](https://servercompass.app/) - the modern way to self host Go applications on your own server.

1. Push this repo to GitHub.
2. Connect your VPS in [Server Compass](https://servercompass.app/).
3. Point Server Compass at your repo - it detects the Dockerfile automatically.
4. Set your environment variables in the dashboard.
5. Deploy.

## Deployed with Server Compass

[Server Compass](https://servercompass.app/) is a self-hosted server management platform that makes it easy to install Go Fiber, deploy Go applications to a VPS, and manage your infrastructure without DevOps expertise.

---

Keywords: self host Go, deploy Go Fiber to VPS, install Go Fiber, Go Fiber docker deployment, self-hosted Go application
