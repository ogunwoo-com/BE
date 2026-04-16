# ── 빌드 스테이지 ─────────────────────────────────────────────
FROM golang:1.22-alpine AS builder

WORKDIR /app
RUN apk add --no-cache gcc musl-dev

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-w -s" -o server ./cmd/server

# ── 실행 스테이지 ──────────────────────────────────────────────
FROM alpine:3.19

WORKDIR /app
RUN apk add --no-cache ca-certificates tzdata curl
ENV TZ=Asia/Seoul

COPY --from=builder /app/server .
RUN mkdir -p /app/uploads

EXPOSE 8080
HEALTHCHECK --interval=15s --timeout=3s --start-period=10s \
  CMD curl -f http://localhost:8080/health || exit 1

ENTRYPOINT ["./server"]
