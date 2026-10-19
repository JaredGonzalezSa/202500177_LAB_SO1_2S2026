FROM golang:alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY main.go ./
RUN go build -o /app/bin/consumer main.go

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/bin/consumer .
CMD ["/app/consumer"]
