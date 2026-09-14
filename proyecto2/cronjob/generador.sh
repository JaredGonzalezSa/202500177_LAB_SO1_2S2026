#!/bin/bash
# generador.sh - Creador aleatorio de contenedores para SO1

# Loop para crear exactamente 5 contenedores
for i in {1..5}
do
    # Generar un número aleatorio entre 1 y 3
    TIPO=$((1 + RANDOM % 3))
    # Generar un ID corto para el nombre del contenedor
    UUID=$(cat /proc/sys/kernel/random/uuid | head -c 6)

    case $TIPO in
        1)
            # 1. Alto Consumo de RAM (Usando la imagen sugerida en el enunciado)
            echo "Creando contenedor de Alto Consumo (RAM)..."
            docker run -d --name "alto_ram_$UUID" roldyoran/go-client
            ;;
        2)
            # 2. Alto Consumo de CPU
            # Usamos alpine instalando 'bc' rápido para hacer el cálculo matemático infinito
            echo "Creando contenedor de Alto Consumo (CPU)..."
            docker run -d --name "alto_cpu_$UUID" alpine sh -c "apk add --no-cache bc && while true; do echo '2^20' | bc > /dev/null; sleep 2; done"
            ;;
        3)
            # 3. Bajo Consumo
            echo "Creando contenedor de Bajo Consumo..."
            docker run -d --name "bajo_$UUID" alpine sleep 240
            ;;
    esac
done

echo "5 contenedores generados exitosamente."