# syntax=docker/dockerfile:1

# Stage 1: Build frontend (Node.js)
FROM node:20-alpine AS frontend-builder
WORKDIR /build/web
COPY web/package.json web/package-lock.json ./
RUN npm ci --ignore-scripts
COPY web ./
RUN npm run build:static

# Stage 2: Prep webui dist
FROM golang:1.26.3-alpine AS webui-prep
WORKDIR /app
COPY --from=frontend-builder /build/web/out /app/server/webui/dist

# Stage 3: Build Go binary
FROM golang:1.26.3-alpine AS go-builder
WORKDIR /build
RUN apk add --no-cache git ca-certificates
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go mod tidy
RUN mkdir -p server/webui/dist
COPY --from=webui-prep /app/server/webui/dist server/webui/dist
RUN CGO_ENABLED=0 GOARCH=amd64 go build -tags embedui -o artex ./cmd/artex

# Stage 4: Runtime
FROM python:3.12-slim-bookworm

RUN apt-get update && apt-get install -y --no-install-recommends \
      ca-certificates ripgrep curl wget vim git jq unzip \
      dnsutils iputils-ping netcat-openbsd inetutils-telnet whois nmap \
    && curl -fsSL https://deb.nodesource.com/setup_20.x | bash - \
    && apt-get install -y --no-install-recommends nodejs \
    && rm -rf /var/lib/apt/lists/*

RUN npm install -g @playwright/mcp@latest @playwright/cli@latest playwright@latest \
    && playwright-cli --help \
    && playwright install --with-deps chromium

WORKDIR /app

COPY --from=go-builder /build/artex /app/artex
COPY --from=webui-prep /app/server/webui/dist /app/server/webui/dist
COPY start.sh /app/start.sh
COPY skills/ /app/skills/

RUN chmod +x /app/artex /app/start.sh

VOLUME ["/app/data"]
EXPOSE 8787 8788
ENTRYPOINT ["/app/start.sh"]
CMD ["-addr", ":8787", "-proxy", ":8788"]
