# 🌐 Cloudflare DDNS Go

> Dynamic DNS updater for Cloudflare written in Go

[![Go Version](https://img.shields.io/badge/Go-1.23+-00ADD8?style=flat&logo=go)](https://go.dev/)
[![Docker](https://img.shields.io/badge/Docker-Ready-2496ED?style=flat&logo=docker)](https://www.docker.com/)
[![License](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

## 📋 Features

- ✅ Automatic IP detection and DNS updates
- ✅ Runs as Docker container
- ✅ Configurable check intervals
- ✅ Structured logging
- ✅ Lightweight (~10MB image)

## 🚀 Quick Start

### Using Docker Compose (Recommended)

1. Clone the repository:

```bash
git clone https://github.com/hugonico7/cloudflare-ddns-go.git
cd ddns-guardian
```

2. Create `.env` file:

```env
CLOUDFLARE_API_TOKEN=your_token_here
CLOUDFLARE_ZONE_ID=your_zone_id
FQDN=yourdomain.com
CHECK_INTERVAL=5m
```

3. Run:

```bash
docker-compose up -d
```

### Configuration

| Variable               | Description                           | Example            |
| ---------------------- | ------------------------------------- | ------------------ |
| `CLOUDFLARE_API_TOKEN` | API token with DNS edit permissions   | `abc123...`        |
| `CLOUDFLARE_ZONE_ID`   | Zone ID from Cloudflare dashboard     | `c77ff21e...`      |
| `FQDN`                 | Fully qualified domain name to update | `home.example.com` |
| `CHECK_INTERVAL`       | How often to check IP                 | `5m`, `1h`, etc    |

### Getting Cloudflare Credentials

1. Go to [Cloudflare Dashboard](https://dash.cloudflare.com)
2. Create API Token with `Zone.DNS - Edit` permission
3. Get your Zone ID from the domain overview page

## 🏗️ Project Structure

```
.
├── cmd/
│   └── ddns/           # Main application
├── internal/
│   ├── cloudflare/      # Cloudflare API client
│   ├── config/          # Configuration management
│   ├── engine/          # Core logic
│   ├── logging/         # Structured logging
│   └── netprobe/        # IP detection & DNS resolution
├── docker-compose.yml
├── Dockerfile
└── README.md
```

## 📊 Logs

View logs:

```bash
docker-compose logs -f
```

Example output:

```json
{"time":"2025-10-23T17:16:20Z","level":"INFO","msg":"Starting IP check cycle"}
{"time":"2025-10-23T17:16:20Z","level":"INFO","msg":"IP address changed, updating DNS","old_ip":"1.1.1.1","new_ip":"0.0.0.0"}
{"time":"2025-10-23T17:16:22Z","level":"INFO","msg":"DNS record updated successfully"}
```

## 🛠️ Development

### Prerequisites

- Go 1.23+
- Docker (optional)

### Build locally

```bash
go build -o ddns ./cmd/ddns
```

### Run locally

```bash
go run ./cmd/ddns/main.go
```

## 🤝 Contributing

This is my first project in Go. Feel free to open an issue or submit a PR.

## ⭐ Show your support

Give a ⭐️ if this project helped you!
