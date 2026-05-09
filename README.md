# Real-Time Server Monitoring System 🚀

A high-performance backend DevOps monitoring tool built with Go, Gin, and WebSockets. Track your server health, Docker containers, and receive instant Telegram alerts when things go wrong.

## ✨ Features

- **Real-Time Dashboard**: Beautiful glassmorphism UI with live CPU/RAM charts.
- **Docker Monitoring**: Live tracking of container status and resource usage.
- **Alert System**: Instant Telegram notifications for high resource usage or container failures.
- **Live Logs**: Stream system logs directly to your browser.
- **REST API**: Production-ready endpoints for metrics, logs, and health checks.
- **Persistence**: SQLite database stores metrics and alert history.

## 🛠 Tech Stack

- **Backend**: GoLang, Gin Framework, GORM (SQLite)
- **Real-Time**: WebSockets (Gorilla)
- **Monitoring**: gopsutil, Docker SDK for Go
- **Alerts**: Telegram Bot API
- **Frontend**: HTML5, Vanilla CSS (Glassmorphism), JavaScript (Chart.js)

## 🚀 Quick Start

### 1. Prerequisites
- Go 1.21+ (if running locally)
- Docker & Docker Compose (optional but recommended)
- Telegram Bot Token (from [@BotFather](https://t.me/botfather))

### 2. Setup Telegram Bot
1. Message `@BotFather` on Telegram to create a bot.
2. Get your `TELEGRAM_BOT_TOKEN`.
3. Message `@userinfobot` to get your `TELEGRAM_CHAT_ID`.
4. Update the `.env` file with these credentials.

### 3. Run Locally
```bash
# Install dependencies
go mod tidy

# Run the server
go run cmd/server/main.go
```
Visit `http://localhost:8080` to see the dashboard.

### 4. Run with Docker
```bash
docker-compose up --build -d
```

## 📂 Project Structure

- `cmd/server`: Application entry point.
- `internal/services`: Core logic for metrics, docker, and alerts.
- `internal/handlers`: REST API and WebSocket controllers.
- `internal/websocket`: Real-time broadcasting hub.
- `ui/`: Dashboard frontend files.

## 📡 API Documentation

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/api/health` | GET | System health status |
| `/api/metrics` | GET | Latest 50 system metrics |
| `/api/containers` | GET | List of all Docker containers |
| `/api/logs` | GET | Recent system logs |
| `/api/alerts/history`| GET | History of triggered alerts |
| `/api/alerts/test` | POST | Trigger a test Telegram alert |

## 📝 License
MIT License.
