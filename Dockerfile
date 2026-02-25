FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-s -w -X main.version=$(git describe --tags --always 2>/dev/null || echo dev)" \
    -o /reflect ./cmd/reflect

FROM alpine:latest

RUN apk --no-cache add ca-certificates

COPY --from=builder /reflect /usr/local/bin/reflect

EXPOSE 9090

ENTRYPOINT ["reflect"]
