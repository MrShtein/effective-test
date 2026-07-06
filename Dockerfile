FROM golang:1.26-alpine AS builder
WORKDIR /src

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download

COPY . .

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -trimpath -ldflags="-s -w" -o /bin/subscription_service ./cmd/api

FROM alpine:latest
RUN apk add --no-cache tzdata ca-certificates && update-ca-certificates

WORKDIR /root/
COPY --from=builder /bin/subscription_service .

CMD ["./subscription_service"]
