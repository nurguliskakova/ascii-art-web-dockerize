# Docker Guide for ASCII Art Web

## 🐳 Docker Overview

This project is fully containerized with a multi-stage Dockerfile that includes:
- **Builder stage**: Go compilation with cache mounts
- **Runtime stage**: Minimal Alpine Linux with security best practices
- **OCI labels**: Container metadata for organization
- **Healthcheck**: Automatic health monitoring
- **Non-root user**: Security hardening

## 🚀 Quick Start

### 1. Build Image
```bash
docker build -t ascii-art-web:0.1.0 .
```

### 2. Run Container
```bash
docker run -d \
  --name ascii-art-web \
  -p 8080:8080 \
  ascii-art-web:0.1.0
```

### 3. Access Application
Open your browser: `http://localhost:8080`

## 📋 Detailed Commands

### Build Options
```bash
# Build with specific tag
docker build -t ascii-art-web:latest .

# Build with build args (if needed)
docker build --build-arg VERSION=1.0.0 -t ascii-art-web:1.0.0 .

# Build without cache
docker build --no-cache -t ascii-art-web:0.1.0 .
```

### Run Options
```bash
# Basic run
docker run -d --name ascii-art-web -p 8080:8080 ascii-art-web:0.1.0

# Run with custom port mapping
docker run -d --name ascii-art-web -p 8081:8080 ascii-art-web:0.1.0

# Run with environment variables
docker run -d --name ascii-art-web \
  -p 8080:8080 \
  -e DEBUG=true \
  ascii-art-web:0.1.0

# Run with volume mounts (for development)
docker run -d --name ascii-art-web \
  -p 8080:8080 \
  -v $(pwd)/html:/app/html \
  -v $(pwd)/banners:/app/banners \
  ascii-art-web:0.1.0
```

### Container Management
```bash
# List running containers
docker ps

# View container logs
docker logs ascii-art-web
docker logs -f ascii-art-web  # Follow logs

# Check container health
docker inspect ascii-art-web | grep -A 10 Health

# Execute commands in container
docker exec -it ascii-art-web sh

# Stop container
docker stop ascii-art-web

# Remove container
docker rm ascii-art-web

# Stop and remove in one command
docker rm -f ascii-art-web
```

## 🔍 Troubleshooting

### Port Already in Use
```bash
# Find what's using port 8080
sudo lsof -nP -iTCP:8080 -sTCP:LISTEN

# Kill process
kill <PID>

# Or use different host port
docker run -d --name ascii-art-web -p 8081:8080 ascii-art-web:0.1.0
```

### Container Won't Start
```bash
# Check container logs
docker logs ascii-art-web

# Check container status
docker ps -a

# Inspect container details
docker inspect ascii-art-web
```

### Health Check Issues
```bash
# Check health status
docker inspect ascii-art-web | grep -A 5 Health

# Test endpoint manually
curl -f http://localhost:8080/

# Check if curl is available in container
docker exec ascii-art-web which curl
```

## 🧹 Cleanup & Maintenance

### Remove Unused Images
```bash
# Remove dangling images
docker image prune -f

# Remove all unused images
docker image prune -a -f

# Remove specific image
docker rmi ascii-art-web:0.1.0
```

### Remove Unused Containers
```bash
# Remove stopped containers
docker container prune -f

# Remove all containers (including running)
docker rm -f $(docker ps -aq)
```

### Remove Unused Networks
```bash
docker network prune -f
```

### Remove Unused Volumes
```bash
docker volume prune -f
```

### Complete System Cleanup
```bash
# Remove everything unused (containers, networks, images, build cache)
docker system prune -a -f --volumes
```

## 🏷️ Container Labels

The container includes OCI labels for organization:
```bash
# View labels
docker inspect ascii-art-web | grep -A 10 Labels

# Labels include:
# - org.opencontainers.image.title
# - org.opencontainers.image.description
# - org.opencontainers.image.version
# - org.opencontainers.image.vendor
# - org.opencontainers.image.authors
```

## 🔒 Security Features

- **Non-root user**: Container runs as `app` user
- **Minimal base image**: Alpine Linux for smaller attack surface
- **Multi-stage build**: No build tools in runtime image
- **Healthcheck**: Monitors application health

## 📊 Monitoring

### Container Stats
```bash
# Real-time container stats
docker stats ascii-art-web

# One-time stats
docker stats --no-stream ascii-art-web
```

### Resource Usage
```bash
# Check memory and CPU usage
docker stats --format "table {{.Container}}\t{{.CPUPerc}}\t{{.MemUsage}}"
```

## 🚀 Production Deployment

### Docker Compose (Recommended)
Create `docker-compose.yml`:
```yaml
version: '3.8'
services:
  ascii-art-web:
    build: .
    ports:
      - "8080:8080"
    restart: unless-stopped
    healthcheck:
      test: ["CMD", "curl", "-f", "http://localhost:8080/"]
      interval: 30s
      timeout: 10s
      retries: 3
      start_period: 40s
```

Run with:
```bash
docker-compose up -d
docker-compose logs -f
docker-compose down
```

### Systemd Service
Create `/etc/systemd/system/ascii-art-web.service`:
```ini
[Unit]
Description=ASCII Art Web Service
Requires=docker.service
After=docker.service

[Service]
Type=oneshot
RemainAfterExit=yes
ExecStart=/usr/bin/docker run -d --name ascii-art-web -p 8080:8080 ascii-art-web:0.1.0
ExecStop=/usr/bin/docker stop ascii-art-web
ExecStopPost=/usr/bin/docker rm ascii-art-web

[Install]
WantedBy=multi-user.target
```

Enable and start:
```bash
sudo systemctl enable ascii-art-web
sudo systemctl start ascii-art-web
sudo systemctl status ascii-art-web
```

## 📚 Additional Resources

- [Docker Documentation](https://docs.docker.com/)
- [Dockerfile Best Practices](https://docs.docker.com/develop/dev-best-practices/dockerfile_best-practices/)
- [OCI Labels Specification](https://github.com/opencontainers/image-spec/blob/main/annotations.md) 