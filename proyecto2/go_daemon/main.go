package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"
)

// Estructuras para mapear el JSON que genera nuestro módulo de Kernel en C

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
	CpuPct uint64 `json:"cpu_pct"` // Nota: Son ticks, puede ser un número muy grande
}

type SysInfo struct {
	Ram      RamInfo       `json:"ram"`
	Procesos []ProcessInfo `json:"procesos"`
}

func main() {
	fmt.Println("Iniciando Daemon Gestor de Contenedores SO1...")
	// Ruta a tu archivo proc (Asegúrate de que el módulo C esté cargado)
	procPath := "/proc/continfo_pr2_so1_202500177"

	// El enunciado pide un loop principal cada 20-60 segundos. Usaremos 20.
	ticker := time.NewTicker(20 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			fmt.Println("\n--- Ejecutando ciclo de análisis ---")
			analizarSistema(procPath)
		}
	}
}

func analizarSistema(procPath string) {
	// 1. Leer archivo /proc
	data, err := os.ReadFile(procPath)
	if err != nil {
		log.Printf("Error leyendo %s: %v\n", procPath, err)
		return
	}

	// 2. Deserializar (Parseo de JSON)
	var sysInfo SysInfo
	err = json.Unmarshal(data, &sysInfo)
	if err != nil {
		log.Printf("Error parseando JSON: %v\n", err)
		return
	}

	// 3. Mostrar un pequeño resumen para verificar
	fmt.Printf("RAM Total: %v MB | RAM Libre: %v MB | Procesos Totales: %d\n",
		sysInfo.Ram.Total, sysInfo.Ram.Free, len(sysInfo.Procesos))
}