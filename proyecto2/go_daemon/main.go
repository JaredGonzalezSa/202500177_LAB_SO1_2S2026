package main

import (
"bufio"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"os/signal"  // <-- NUEVO
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
	"github.com/redis/go-redis/v9"
)

// --- ESTRUCTURAS PARA EL JSON DEL KERNEL ---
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

// --- ESTRUCTURAS INTERNAS ---
type ContenedorData struct {
	ID  string
	PID int
}

type ContStats struct {
	ID  string
	RAM uint64
	CPU uint64
}

// --- VARIABLES GLOBALES ---
var rdb *redis.Client
var cli *client.Client
var ctx = context.Background()

// Mapa y Mutex para guardar los contenedores que estamos esperando que mueran
var esperandoConfirmacion = make(map[int]string)
var mu sync.Mutex

func main() {
	fmt.Println("Iniciando Daemon Gestor de Contenedores SO1...")

	// --- 1. REQUISITO: INICIALIZAR ENTORNO DESDE GO ---
	inicializarEntorno()

	// --- 2. CAPTURAR CTRL+C PARA LIMPIAR (REQUISITO FINALIZACIÓN) ---
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-c
		fmt.Println("\n[GO] Señal de apagado recibida. Limpiando entorno...")
		limpiarEntorno()
		os.Exit(0)
	}()

	// 3. Conectar a Valkey
	rdb = redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatalf("Error conectando a Valkey: %v", err)
	}

	// 4. Conectar a Docker
	var err error
	cli, err = client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		log.Fatalf("Error conectando a Docker: %v", err)
	}

	// 5. Iniciar la Sonda eBPF en segundo plano (Goroutine)
	go escucharSondaEBPF()

	// 6. Ciclo principal de monitoreo (cada 20 segundos)
	procPath := "/proc/continfo_pr2_so1_202500177"
	ticker := time.NewTicker(20 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		analizarSistema(procPath)
	}
}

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
		
		// El script de Python imprime: pid_emisor,pid_receptor,señal
		partes := strings.Split(linea, ",")
		
		if len(partes) == 3 {
			pidReceptor, _ := strconv.Atoi(partes[1])
			
			// Bloquear memoria compartida para buscar el PID de forma segura
			mu.Lock()
			if idContenedor, existe := esperandoConfirmacion[pidReceptor]; existe {
				fmt.Printf("\n[eBPF] -> CONFIRMACIÓN REAL KERNEL: Contenedor %s (PID: %d) recibió señal de muerte.\n", idContenedor[:10], pidReceptor)
				
				// REQUISITO CUMPLIDO: Registrar evento en Valkey SOLO cuando eBPF lo confirma
				rdb.Incr(ctx, "total_contenedores_eliminados")
				
				timestamp := time.Now().Unix()
				rdb.LPush(ctx, "ebpf_event_time", timestamp)
				rdb.LTrim(ctx, "ebpf_event_time", 0, 99)
				
				// Quitar del mapa de pendientes
				delete(esperandoConfirmacion, pidReceptor)
			}
			mu.Unlock()
		}
	}
}

func analizarSistema(procPath string) {
	fmt.Println("\n--- Ejecutando ciclo de análisis ---")
	
	// 1. Leer módulo del Kernel
	data, err := os.ReadFile(procPath)
	if err != nil {
		return
	}

	var sysInfo SysInfo
	json.Unmarshal(data, &sysInfo)

	// 2. Enviar métricas de RAM general a Valkey
	rdb.Set(ctx, "ram_total", sysInfo.Ram.Total, 0)
	rdb.Set(ctx, "ram_used", sysInfo.Ram.Used, 0)
	rdb.Set(ctx, "ram_free", sysInfo.Ram.Free, 0)
	
	timestamp := time.Now().Unix()
	rdb.LPush(ctx, "ram_history_time", timestamp)
	rdb.LPush(ctx, "ram_history_value", sysInfo.Ram.Used)
	rdb.LTrim(ctx, "ram_history_time", 0, 99)
	rdb.LTrim(ctx, "ram_history_value", 0, 99)

	// 3. Obtener contenedores de Docker
	contenedores, err := cli.ContainerList(ctx, container.ListOptions{})
	if err != nil {
		return
	}

	var altos []ContenedorData
	var bajos []ContenedorData
	var statsList []ContStats

	// 4. Cruzar datos de Docker con datos del Kernel
	for _, cont := range contenedores {
		// Ignorar infraestructura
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

		// Guardar estadísticas para el Top 5
		statsList = append(statsList, ContStats{ID: cont.ID[:8], RAM: ramReal, CPU: cpuReal})

		// Clasificación dinámica (Umbrales)
		umbralRAM := uint64(8000)
		umbralCPU := uint64(50000000)

		dataCont := ContenedorData{ID: cont.ID, PID: pidDocker}

		if ramReal > umbralRAM || cpuReal > umbralCPU {
			altos = append(altos, dataCont)
		} else {
			bajos = append(bajos, dataCont)
		}
	}
	// --- LÓGICA TOP 5 REAL (VERSIÓN JSON PARA GRAFANA) ---
	// 1. Top 5 RAM
	sort.Slice(statsList, func(i, j int) bool {
		return statsList[i].RAM > statsList[j].RAM
	})
	mapRAM := make(map[string]uint64)
	for i := 0; i < 5 && i < len(statsList); i++ {
		mapRAM[statsList[i].ID] = statsList[i].RAM
	}
	// Convertimos el mapa a una cadena JSON perfecta
	jsonRAM, _ := json.Marshal(mapRAM)
	rdb.Set(ctx, "top5_ram", jsonRAM, 0)

	// 2. Top 5 CPU
	sort.Slice(statsList, func(i, j int) bool {
		return statsList[i].CPU > statsList[j].CPU
	})
	mapCPU := make(map[string]uint64)
	for i := 0; i < 5 && i < len(statsList); i++ {
		mapCPU[statsList[i].ID] = statsList[i].CPU
	}
	jsonCPU, _ := json.Marshal(mapCPU)
	rdb.Set(ctx, "top5_cpu", jsonCPU, 0)
	// -------------------------

	fmt.Printf("Contenedores detectados -> Altos: %d | Bajos: %d\n", len(altos), len(bajos))

	// 6. Ejecutar política de balanceo estricto (3 Bajos / 2 Altos)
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

// Función auxiliar para enviar señal de muerte directa al Kernel
func matarContenedor(cont ContenedorData) {
	fmt.Printf("-> [GO] Disparando sys_kill DIRECTO al contenedor %s (PID: %d)...\n", cont.ID[:10], cont.PID)
	
	// Añadir al mapa de espera ANTES de disparar para que eBPF lo encuentre
	mu.Lock()
	esperandoConfirmacion[cont.PID] = cont.ID
	mu.Unlock()

	// Enviar señal a nivel kernel (Esto será interceptado y bloqueado por Docker, pero eBPF ya lo habrá registrado)
	err := syscall.Kill(cont.PID, syscall.SIGTERM)
	if err != nil && !strings.Contains(err.Error(), "permission denied") {
		// Ignoramos el error "permission denied" porque es esperado por la seguridad de los namespaces de Docker
		log.Printf("Error enviando sys_kill al PID %d: %v", cont.PID, err)
	}

	// Limpiar el contenedor del registro de Docker
	cli.ContainerRemove(ctx, cont.ID, container.RemoveOptions{Force: true})
}

// --- FUNCIONES DE AUTOMATIZACIÓN ---

func inicializarEntorno() {
	fmt.Println("[AUTO] Levantando contenedores de Grafana y Valkey...")
	exec.Command("docker-compose", "up", "-d").Run()

	fmt.Println("[AUTO] Cargando módulo de Kernel en C...")
	// Ejecuta el comando de inserción. Asume que el .ko está compilado en la carpeta kernel_module
	exec.Command("sudo", "insmod", "../kernel_module/sysinfo.ko").Run()

	fmt.Println("[AUTO] Configurando el Cronjob en el sistema...")
	// CAMBIA ESTA RUTA POR TU RUTA REAL COMPLETA HACIA generador.sh
	rutaScript := "/home/jaredgonsa/USAC/SO1/202500177_LAB_SO1_2S2026/proyecto2/cronjob/generador.sh"
	cronCmd := fmt.Sprintf("(crontab -l 2>/dev/null; echo '* * * * * %s') | crontab -", rutaScript)
	exec.Command("bash", "-c", cronCmd).Run()
}

func limpiarEntorno() {
	fmt.Println("[AUTO] Eliminando Cronjob...")
	// Borra todas las tareas del cronjob del usuario
	exec.Command("crontab", "-r").Run()

	fmt.Println("[AUTO] Removiendo módulo de Kernel...")
	exec.Command("sudo", "rmmod", "sysinfo").Run()
	
	fmt.Println("[AUTO] Limpieza finalizada. ¡Adiós!")
}