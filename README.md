<div align="center">

<img src="web/icon.png" width="80" alt="PicoBeacon" />

# PicoBeacon

**A lightweight, single-binary self-hosted uptime monitor & status page built with Go.**

[![CI](https://github.com/s245n2d/picobeacon/actions/workflows/ci.yml/badge.svg)](https://github.com/s245n2d/picobeacon/actions/workflows/ci.yml)
[![Go Version](https://img.shields.io/badge/Go-1.26+-00ADD8?style=flat-square&logo=go&logoColor=white)](https://go.dev/)
[![Release](https://img.shields.io/github/v/release/s245n2d/picobeacon?style=flat-square)](https://github.com/s245n2d/picobeacon/releases)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg?style=flat-square)](LICENSE)
[![Docker](https://img.shields.io/badge/Docker-Ready-2496ED?style=flat-square&logo=docker&logoColor=white)](Dockerfile)
[![Zero Dependencies](https://img.shields.io/badge/Dependencies-Zero-2ea043?style=flat-square)](#features)
[![Last Commit](https://img.shields.io/github/last-commit/s245n2d/picobeacon?style=flat-square)](https://github.com/s245n2d/picobeacon/commits)
[![GitHub Stars](https://img.shields.io/github/stars/s245n2d/picobeacon?style=flat-square)](https://github.com/s245n2d/picobeacon/stargazers)

[English](README.md) | [日本語](README.ja.md)

[Features](#features) • [Quick Start](#quick-start) • [Docker](#run-with-docker) • [API](#api) • [Contributing](#contributing)

</div>

---

## Features

| Feature | Description |
| :--- | :--- |
| **Single Binary** | Pure Go standard library with embedded Web UI (`embed.FS`). No Node.js or external DB required. |
| **Lightweight** | Runs comfortably in ~20MB RAM — ideal for small VPS or edge nodes. |
| **Public Status Page** | Built-in dark-mode status page with real-time heartbeat bars, uptime percentage, and EN/JA toggle. |
| **Webhook Alerts** | Instant notifications to Discord, Slack, or any custom webhook when a service goes down or recovers. |
| **Simple Persistence** | Stores monitor configs and heartbeat history in a single JSON file (`data/monitors.json`). |

## Quick Start

### Run directly with Go
```bash
go run .
```
Open **http://localhost:8080** in your browser.

### Run with Docker
```bash
docker build -t picobeacon .
docker run -d -p 8080:8080 -v $(pwd)/data:/app/data --name picobeacon picobeacon
```

### Build from Source (Linux / macOS / Windows)
```bash
go build -ldflags="-s -w" -o picobeacon .
./picobeacon -addr :8080 -data data/monitors.json
```

## API

- `GET /api/monitors` — List all monitors (`?public=true` for public status page only)
- `POST /api/monitors` — Add a new monitor
  ```json
  {
    "name": "My API",
    "url": "https://api.example.com/health",
    "interval_sec": 30,
    "webhook_url": "https://discord.com/api/webhooks/...",
    "public": true
  }
  ```
- `DELETE /api/monitors/{id}` — Remove a monitor

## Contributing

Contributions, issues, and feature requests are welcome.

## License

[MIT](LICENSE)
