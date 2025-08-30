# ASCII Art Web (Dockerized)

## 📝 Description

**ASCII Art Web** is a web-based version of the classic `ascii-art` console project written in Go. It allows users to input text, select a banner style, and generate ASCII art directly in their browser.

This repository includes a production-ready multi-stage Dockerfile, container metadata (OCI labels), and a healthcheck. You can run the application locally with Go or via Docker.

---

## 👤 Author

- niskakova & azhagpar & dkenzheg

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
docker image build -f Dockerfile -t dockerimage . 
```

### Run container
```bash
docker container run -p 8080:8080 --detach --name ascii-container dockerimage

docker images
```

Open: `http://localhost:8080`



### Stop and remove
```bash
docker stop ascii-container && docker rm ascii-container

docker ps -a
```

### See the file system
```bash
docker exec -it ascii-container /bin/bash

ls -l

#To exit the container and return to your host system:
exit
```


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