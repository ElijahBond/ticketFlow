# сборка бинарника
FROM golang:1.26 AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /app/simulator-server ./payment-simulator

# сборка образа
FROM alpine:3.23
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=builder /app/simulator-server ./payment-simulator
CMD ["./payment-simulator"]
