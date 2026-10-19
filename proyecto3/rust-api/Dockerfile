# Etapa 1: Compilación (Builder)
FROM rust:slim-bookworm AS builder
WORKDIR /app

# Copiar manifiestos y código fuente
COPY Cargo.toml ./
COPY src ./src

# Compilar en modo optimizado (--release)
RUN cargo build --release

# Etapa 2: Imagen ligera de ejecución
FROM debian:bookworm-slim
WORKDIR /app

# Instalar certificados raíz y crear directorio /app/secretos (para la prueba de Falco más adelante)
RUN apt-get update && apt-get install -y ca-certificates && rm -rf /var/lib/apt/lists/* \
    && mkdir -p /app/secretos \
    && echo "CLAVE_MILITAR_CONFIDENCIAL_202500177" > /app/secretos/codigos_nucleares.txt

COPY --from=builder /app/target/release/rust-api /app/rust-api

EXPOSE 8080
CMD ["/app/rust-api"]