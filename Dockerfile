FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod ./
COPY go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o server-app ./cmd/main.go

FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/server-app .
COPY .env .env

EXPOSE 3000

CMD ["./server-app"]