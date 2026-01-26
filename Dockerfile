# Build Stage
FROM golang:1.25 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /app/server cmd/server/main.go

# Run Stage
FROM alpine:3.18

WORKDIR /app

COPY --from=builder /app/server .
COPY config/config.yaml config/config.yaml

EXPOSE 8080

CMD ["./server"]
