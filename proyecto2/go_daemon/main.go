package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
	"github.com/redis/go-redis/v9"
)

type RamInfo struct {
	Total uint64 `json:"total"`
	Free  uint64 `json:"free"`
	Used  uint64 `json:"used"`
}

type ProcessInfo struct {
	PID    int    `json:"pid"`
	Name   string `json:"name"`
	VSZ    uint64 `json:"vsz"`
	RSS    uint64 `json:"rss"`
	MemPct uint64 `json:"mem_pct"`
	CpuPct uint64 `json:"cpu_pct"`
}

type SysInfo struct {
	Ram      RamInfo       `json:"ram"`
	Procesos []ProcessInfo `json:"procesos"`
}

// Variables globales para los clientes
var rdb *redis.Client
var cli *client.Client
var ctx = context.Background()

func main() {
	fmt.Println("Iniciando Daemon Gestor de Contenedores SO1...")

	// 1. Conexión a Valkey (Redis)
	rdb = redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})
	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatalf("Error conectando a Valkey: %v", err)
	}
	fmt.Println("Conexión a Valkey exitosa.")

	// 2. Conexión a Docker
	var err error
	cli, err = client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		log.Fatalf("Error conectando a Docker: %v", err)
	}
	fmt.Println("Conexión a Docker exitosa.")

	// Ruta al proc
	procPath := "/proc/continfo_pr2_so1_202500177"
	ticker := time.NewTicker(20 * time.Second)
	defer ticker.Stop()

	// Loop principal simplificado usando for range
	for range ticker.C {
		analizarSistema(procPath)
	}
}

func analizarSistema(procPath string) {
	fmt.Println("\n--- Ejecutando ciclo de análisis ---")
	data, err := os.ReadFile(procPath)
	if err != nil {
		log.Printf("Error leyendo proc: %v", err)
		return
	}

	var sysInfo SysInfo
	if err := json.Unmarshal(data, &sysInfo); err != nil {
		log.Printf("Error parseando JSON: %v", err)
		return
	}

	// 1. Guardar métricas en Valkey
	rdb.Set(ctx, "ram_total", sysInfo.Ram.Total, 0)
	rdb.Set(ctx, "ram_used", sysInfo.Ram.Used, 0)
	rdb.Set(ctx, "ram_free", sysInfo.Ram.Free, 0)
	
	timestamp := time.Now().Unix()
	rdb.LPush(ctx, "ram_history_time", timestamp)
	rdb.LPush(ctx, "ram_history_value", sysInfo.Ram.Used)
	rdb.LTrim(ctx, "ram_history_time", 0, 99)
	rdb.LTrim(ctx, "ram_history_value", 0, 99)

	// 2. Obtener contenedores vivos de Docker
	contenedores, err := cli.ContainerList(ctx, container.ListOptions{})
	if err != nil {
		log.Printf("Error obteniendo contenedores: %v", err)
		return
	}

	var altosRAM []string
	var bajosRAM []string

	// 3. Cruzar PIDs de Docker con PIDs del Kernel para sacar consumo REAL
	for _, cont := range contenedores {
		// IGNORAR Grafana y Valkey
		if cont.Names[0] == "/grafana_dashboard" || cont.Names[0] == "/valkey_db" {
			continue
		}

		infoContenedor, err := cli.ContainerInspect(ctx, cont.ID)
		if err != nil {
			continue
		}
		pidDocker := infoContenedor.State.Pid

		var ramReal uint64 = 0
		var cpuReal uint64 = 0
		for _, procesoKernel := range sysInfo.Procesos {
			if procesoKernel.PID == pidDocker {
				ramReal = procesoKernel.RSS    // Memoria en KB
				cpuReal = procesoKernel.CpuPct // Ticks de CPU
				break
			}
		}

		// CLASIFICACIÓN DINÁMICA: Evaluamos RAM y CPU
		umbralRAM := uint64(8000)     // 8 MB
		umbralCPU := uint64(50000000) // 50 millones de ticks

		if ramReal > umbralRAM || cpuReal > umbralCPU {
			altosRAM = append(altosRAM, cont.ID)
		} else {
			bajosRAM = append(bajosRAM, cont.ID)
		}
	}

	fmt.Printf("Contenedores detectados -> Altos (RAM/CPU): %d | Bajos: %d\n", len(altosRAM), len(bajosRAM))

	// 4. LÓGICA DE BALANCE (Regla: 3 Bajos / 2 Altos)
	if len(bajosRAM) > 3 {
		exceso := len(bajosRAM) - 3
		fmt.Printf("Exceso de contenedores BAJOS: Eliminando %d...\n", exceso)
		for i := 0; i < exceso; i++ {
			matarContenedor(bajosRAM[i])
		}
	}

	if len(altosRAM) > 2 {
		exceso := len(altosRAM) - 2
		fmt.Printf("Exceso de contenedores ALTOS: Eliminando %d...\n", exceso)
		for i := 0; i < exceso; i++ {
			matarContenedor(altosRAM[i])
		}
	}
}

// Función auxiliar para detener
func matarContenedor(id string) {
	fmt.Printf("-> Deteniendo contenedor: %s\n", id[:10])
	timeout := 1 
	err := cli.ContainerStop(ctx, id, container.StopOptions{Timeout: &timeout})
	if err != nil {
		log.Printf("Error deteniendo contenedor %s: %v", id[:10], err)
		return
	}
	cli.ContainerRemove(ctx, id, container.RemoveOptions{Force: true})
	fmt.Printf("-> Contenedor %s eliminado exitosamente.\n", id[:10])
}