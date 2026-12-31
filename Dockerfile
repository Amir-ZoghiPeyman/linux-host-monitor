# Stage 1: Build
FROM golang:1.26-alpine AS builder
WORKDIR /src

ENV GOTOOLCHAIN=auto

COPY go.mod go.sum* ./
RUN if [ -f go.sum ]; then go mod download; fi

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o /out/linux-host-monitor ./cmd/server

# Stage 2: Runtime
FROM alpine:3.21
RUN adduser -D -H -u 10001 appuser
WORKDIR /app

COPY --from=builder /out/linux-host-monitor /usr/local/bin/linux-host-monitor

EXPOSE 8080
USER appuser

ENTRYPOINT ["/usr/local/bin/linux-host-monitor"]
