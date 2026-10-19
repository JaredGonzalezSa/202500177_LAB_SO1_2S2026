# Etapa 1: Builder
FROM golang:alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY proto/ ./proto/
COPY go-deployment-2/ ./go-deployment-2/
RUN go build -o /app/bin/go-dep2 ./go-deployment-2/main.go

# Etapa 2: Ejecución
FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/bin/go-dep2 .