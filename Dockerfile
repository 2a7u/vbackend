# ---- Stage 1: Build embedded Vite + React + TypeScript portal ----
FROM node:22-alpine AS web-builder
WORKDIR /web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

# ---- Stage 2: Build static Go binary with embedded web/dist ----
FROM golang:alpine AS go-builder
RUN apk add --no-cache tzdata ca-certificates
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=web-builder /web/dist ./web/dist
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/venus_server ./cmd/server

# ---- Stage 3: Minimal production runtime ----
FROM alpine:3.20
RUN apk add --no-cache tzdata ca-certificates \
    && cp /usr/share/zoneinfo/Asia/Baghdad /etc/localtime \
    && echo "Asia/Baghdad" > /etc/timezone
ENV TZ=Asia/Baghdad
WORKDIR /app
COPY --from=go-builder /out/venus_server /app/venus_server
EXPOSE 8080
ENV PORT=8080
ENTRYPOINT ["/app/venus_server"]
