# Etapa 1: Builder
FROM golang:alpine AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

# Copiar los protobufs y el código
COPY proto/ ./proto/
COPY go-deployment-1/ ./go-deployment-1/

# Compilar
RUN go build -o /app/bin/go-dep1 ./go-deployment-1/main.go

# Etapa 2: Imagen ligera de ejecución
FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/bin/go-dep1 .

# El comando se inyectará desde Kubernetes según la variable ROLE