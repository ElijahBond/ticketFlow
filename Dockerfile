# сборка бинарника
FROM golang:1.26 AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /app/ticketFlow .

# сборка образа
FROM alpine:3.23
WORKDIR /app
COPY --from=builder /app/ticketFlow ./ticketflow
CMD ["./ticketflow"]