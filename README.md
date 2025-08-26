# ASCII Art Web (Dockerized)

## 📝 Description

**ASCII Art Web** is a web-based version of the classic `ascii-art` console project written in Go. It allows users to input text, select a banner style, and generate ASCII art directly in their browser.

This repository includes a production-ready multi-stage Dockerfile, container metadata (OCI labels), and a healthcheck. You can run the application locally with Go or via Docker.

---

## 👤 Author

- Your Name

---

## 🚀 Getting Started

### ✅ Prerequisites

- Go 1.22 (for local run)
- Docker (for containerized run)

### 📦 Clone

```bash
git clone <your-repo-url> ascii-art-web
cd ascii-art-web
```

---

## ▶️ Run Locally (Go)

```bash
go run .
```

App will start on: `http://localhost:8080`

---

## 🐳 Run with Docker

### Build image
```bash
docker build -t ascii-art-web:0.1.0 .
```

### Run container
```bash
docker run -d \
  --name ascii-art-web \
  -p 8080:8080 \
  --label org.opencontainers.image.title="ascii-art-web" \
  --label org.opencontainers.image.version="0.1.0" \
  ascii-art-web:0.1.0
```

Open: `http://localhost:8080`

### Check health and logs
```bash
docker ps
docker logs -f ascii-art-web
```

### Stop and remove
```bash
docker stop ascii-art-web && docker rm ascii-art-web
```

### Prune unused Docker objects (garbage collection)
Be careful: these remove unreferenced objects.
```bash
# Dangling images
docker image prune -f

# Unused images (not just dangling)
docker image prune -a -f

# Unused volumes
docker volume prune -f

# Unused networks
docker network prune -f

# Everything unused (containers, networks, images, build cache)
docker system prune -a -f --volumes
```

---

## 🧱 Dockerfile Highlights

- Multi-stage build (small runtime image)
- Non-root user
- OCI labels (metadata)
- Healthcheck hitting `/`

---

## 🧩 Project structure

```
ascii-art-web/
│
├── main.go               // Main entry point and router
├── handlers/             // HTTP request handlers
│   └── handler.go
├── art/                  // ASCII art rendering logic
│   └── art.go
├── banners/              // Font files (banner styles)
│   ├── standard.txt
│   ├── shadow.txt
│   └── thinkertoy.txt
├── html/                 // Static HTML, JS, CSS
│   ├── index.html
│   ├── script.js
│   └── styles.css
├── Dockerfile            // Multi-stage Docker build
├── .dockerignore         // Docker context excludes
└── README.md             // This file
```