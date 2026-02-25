FROM golang:1.23-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /todo-api .

FROM alpine:latest

RUN apk --no-cache add ca-certificates

COPY --from=builder /todo-api /usr/local/bin/todo-api

EXPOSE 8080

ENTRYPOINT ["todo-api"]
