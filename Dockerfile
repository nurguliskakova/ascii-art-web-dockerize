FROM golang:1.24.2-alpine AS builder
WORKDIR /app
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w"  -o server .


FROM alpine:3.19
RUN apk add --no-cache bash

RUN apk add --no-cache ca-certificates && \ 
update-ca-certificates

WORKDIR /app
COPY --from=builder /app/server .
COPY --from=builder /app/banners ./banners
COPY --from=builder /app/html ./html
 
EXPOSE 8080
CMD ["./server"]






# # syntax=docker/dockerfile:1.7-labs

# # --- Builder stage ---
# FROM golang:1.22-alpine AS builder
# WORKDIR /app

# # Enable Go modules and use faster mirrors if needed
# ENV CGO_ENABLED=0 GOOS=linux GOARCH=amd64

# # Only copy go.mod first to leverage build cache
# COPY go.mod ./
# RUN --mount=type=cache,target=/go/pkg/mod \
#     go mod download || true

# # Copy the rest of the source
# COPY . .

# # Build the binary
# RUN --mount=type=cache,target=/go/pkg/mod \
#     --mount=type=cache,target=/root/.cache/go-build \
#     go build -trimpath -ldflags "-s -w" -o /ascii-art-web ./

# # --- Runtime stage ---
# FROM alpine:3.20
# WORKDIR /app

# # Install minimal runtime deps for healthcheck and TLS
# RUN apk add --no-cache ca-certificates curl

# # Create non-root user
# RUN addgroup -S app && adduser -S app -G app

# # Copy binary and required assets
# COPY --from=builder /ascii-art-web /usr/local/bin/ascii-art-web
# COPY html/ ./html/
# COPY banners/ ./banners/

# # Expose port
# EXPOSE 8080

# # OCI labels (metadata)
# LABEL org.opencontainers.image.title="ascii-art-web" \
#       org.opencontainers.image.description="ASCII Art web server in Go" \
#       org.opencontainers.image.source="https://example.com/your-repo" \
#       org.opencontainers.image.licenses="MIT" \
#       org.opencontainers.image.version="0.1.0" \
#       org.opencontainers.image.vendor="ascii-art" \
#       org.opencontainers.image.authors="Your Name <you@example.com>"

# # Healthcheck hitting root endpoint
# HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \
#   CMD curl -fsS http://127.0.0.1:8080/ || exit 1

# USER app

# # Default command
# CMD ["/usr/local/bin/ascii-art-web"]