# Multi-stage build for AgentVault Go Control Plane (SRS v2.0 Section 5.1)
FROM golang:1.24-alpine AS builder

WORKDIR /src

# Download dependencies first for layer caching
COPY go.mod go.sum ./
RUN go mod download

# Copy source and build static binaries
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server && \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/migrate ./cmd/migrate

# Minimal non-root runtime image
FROM alpine:3.21

RUN adduser -D -u 10001 -g agentvault agentvault

WORKDIR /app
COPY --from=builder /out/server /app/server
COPY --from=builder /out/migrate /app/migrate

USER 10001:10001
EXPOSE 8090

ENTRYPOINT ["/app/server"]
