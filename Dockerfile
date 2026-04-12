FROM golang:1.26-alpine3.23 AS builder

WORKDIR /app

RUN apk add --no-cache ca-certificates

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

COPY . .

# build binary
RUN --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux \
    go build -tags migrate -o /bin/app ./cmd/api


FROM scratch

# app binary
COPY --from=builder /bin/app /app

# migrations
COPY --from=builder /app/migrations /migrations

# optional config folder
COPY --from=builder /app/config /config

USER 1000:1000

ENTRYPOINT ["/app"]