package main

import (
"bufio"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"syscall" // Para enviar señales a procesos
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

type ContenedorData struct {
	ID  string
	PID int
}

var rdb *redis.Client
var cli *client.Client
var ctx = context.Background()

// Mapa y Mutex para guardar los contenedores que estamos esperando que mueran
var esperandoConfirmacion = make(map[int]string)
var mu sync.Mutex

func main() {
	fmt.Println("Iniciando Daemon Gestor de Contenedores SO1...")

	rdb = redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatalf("Error conectando a Valkey: %v", err)
	}

	var err error
	cli, err = client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		log.Fatalf("Error conectando a Docker: %v", err)
	}

	// Iniciar la Sonda eBPF en segundo plano (Goroutine)
	go escucharSondaEBPF()

	procPath := "/proc/continfo_pr2_so1_202500177"
	ticker := time.NewTicker(20 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		analizarSistema(procPath)
	}
}

// HILO SECUNDARIO: Escucha perpetua de eBPF
// HILO SECUNDARIO: Escucha perpetua de eBPF
func escucharSondaEBPF() {
	fmt.Println("[eBPF] Iniciando sonda en el Kernel...")
	
	cmd := exec.Command("python3", "-u", "../ebpf/sonda.py")
	cmd.Stderr = os.Stderr 

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		log.Fatalf("Error creando pipe para eBPF: %v", err)
	}
	
	if err := cmd.Start(); err != nil {
		log.Fatalf("Error arrancando sonda eBPF: %v", err)
	}

	scanner := bufio.NewScanner(stdout)
	for scanner.Scan() {
		linea := scanner.Text()
		
		// SUPER DEBUG: Esto imprimirá absolutamente todo lo que eBPF intente decir
		//fmt.Printf("[DEBUG eBPF Raw] %s\n", linea)

		partes := strings.Split(linea, ",")
		
		if len(partes) == 3 {
			pidReceptor, _ := strconv.Atoi(partes[1])
			
			mu.Lock()
			if idContenedor, existe := esperandoConfirmacion[pidReceptor]; existe {
				fmt.Printf("\n[eBPF] -> CONFIRMACIÓN REAL KERNEL: Contenedor %s (PID: %d) recibió señal de muerte.\n", idContenedor[:10], pidReceptor)
				
				rdb.Incr(ctx, "total_contenedores_eliminados")
				
				timestamp := time.Now().Unix()
				rdb.LPush(ctx, "ebpf_event_time", timestamp)
				rdb.LTrim(ctx, "ebpf_event_time", 0, 99)
				
				delete(esperandoConfirmacion, pidReceptor)
			}
			mu.Unlock()
		}
	}
}

func analizarSistema(procPath string) {
	fmt.Println("\n--- Ejecutando ciclo de análisis ---")
	data, err := os.ReadFile(procPath)
	if err != nil {
		return
	}

	var sysInfo SysInfo
	json.Unmarshal(data, &sysInfo)

	// Métricas de RAM a Valkey
	rdb.Set(ctx, "ram_total", sysInfo.Ram.Total, 0)
	rdb.Set(ctx, "ram_used", sysInfo.Ram.Used, 0)
	rdb.Set(ctx, "ram_free", sysInfo.Ram.Free, 0)
	
	timestamp := time.Now().Unix()
	rdb.LPush(ctx, "ram_history_time", timestamp)
	rdb.LPush(ctx, "ram_history_value", sysInfo.Ram.Used)
	rdb.LTrim(ctx, "ram_history_time", 0, 99)
	rdb.LTrim(ctx, "ram_history_value", 0, 99)

	contenedores, err := cli.ContainerList(ctx, container.ListOptions{})
	if err != nil {
		return
	}

	var altos []ContenedorData
	var bajos []ContenedorData

	for _, cont := range contenedores {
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
				ramReal = procesoKernel.RSS
				cpuReal = procesoKernel.CpuPct
				break
			}
		}

		// Clasificación
		umbralRAM := uint64(8000)
		umbralCPU := uint64(50000000)

		dataCont := ContenedorData{ID: cont.ID, PID: pidDocker}

		if ramReal > umbralRAM || cpuReal > umbralCPU {
			altos = append(altos, dataCont)
		} else {
			bajos = append(bajos, dataCont)
		}
	}

	fmt.Printf("Contenedores detectados -> Altos: %d | Bajos: %d\n", len(altos), len(bajos))

	// Lógica de Balance
	if len(bajos) > 3 {
		for i := 0; i < len(bajos)-3; i++ {
			matarContenedor(bajos[i])
		}
	}
	if len(altos) > 2 {
		for i := 0; i < len(altos)-2; i++ {
			matarContenedor(altos[i])
		}
	}
}

func matarContenedor(cont ContenedorData) {
	fmt.Printf("-> [GO] Disparando sys_kill DIRECTO al contenedor %s (PID: %d)...\n", cont.ID[:10], cont.PID)
	
	// 1. Añadimos al mapa de espera antes de disparar
	mu.Lock()
	esperandoConfirmacion[cont.PID] = cont.ID
	mu.Unlock()

	// 2. Go envía la señal SIGTERM (15) directamente al Kernel (¡Esto es lo que eBPF va a interceptar con el PID exacto!)
	err := syscall.Kill(cont.PID, syscall.SIGTERM)
	if err != nil {
		log.Printf("Error enviando sys_kill al PID %d: %v", cont.PID, err)
	}

	// 3. Le decimos a Docker que limpie el "cadáver" del contenedor de su registro
	cli.ContainerRemove(ctx, cont.ID, container.RemoveOptions{Force: true})
}