FROM golang:1.26-alpine3.23 AS builder

WORKDIR /app

RUN apk add --no-cache ca-certificates

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

COPY . .

# build binary (FIXED PATH)
RUN --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux \
    go build -tags migrate -o /bin/app ./cmd/api


FROM scratch

# SSL certificates (required for GitHub API HTTPS)
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

# app binary
COPY --from=builder /bin/app /app

# migrations (needed for startup migration tool)
COPY --from=builder /app/migrations /migrations

# optional config folder (only if you actually use it)
COPY --from=builder /app/config /config

# run as non-root (good practice, but optional for scratch)
USER 1000:1000

ENTRYPOINT ["/app"]