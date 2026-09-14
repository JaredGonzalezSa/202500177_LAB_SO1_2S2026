package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// --- VARIABLES GLOBALES (Para IPs) ---
// Por ahora apuntan a "localhost" en distintos puertos para pruebas locales.
// Cuando pasemos esto a los contenedores, pondremos las IPs reales de las VMs.
var ipAPI2 = "192.168.122.2:8081" // API 2 está en la misma VM1
var ipAPI3 = "192.168.122.173:8082" // API 3 está en la VM2

// --- ESTRUCTURAS DE DATOS ---
type HealthResponse struct {
	Status    string `json:"status"`
	Message   string `json:"message"`
	Timestamp string `json:"timestamp"`
	VM        int    `json:"VM"`
	Carnet    string `json:"carnet"`
}

type CallResponse struct {
	ApiName    string `json:"apiname"`
	Message    string `json:"message"`
	Connection bool   `json:"connection"`
	Carnet     string `json:"carnet"`
}

// --- MANEJADORES (HANDLERS) ---

// 1. Endpoint: /health (Tu servidor propio)
func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	response := HealthResponse{
		Status:    "UP",
		Message:   "API1 is Ready",
		Timestamp: time.Now().Format(time.RFC3339),
		VM:        1,
		Carnet:    "202500177",
	}
	json.NewEncoder(w).Encode(response)
}

// 2. Función genérica para preguntar el estado a otra API
func checkOtherAPI(w http.ResponseWriter, targetURL string, apiNumber string, vmNumber string) {
	w.Header().Set("Content-Type", "application/json")

	// Configuramos un "cliente" web con un límite de tiempo de 2 segundos
	client := http.Client{
		Timeout: 2 * time.Second,
	}

	// Intentamos entrar a la URL objetivo
	resp, err := client.Get(targetURL)

	response := CallResponse{
		ApiName: "API" + apiNumber,
		Carnet:  "202500177",
	}

	// Evaluamos si hubo un error de conexión (VM apagada) o un código diferente a 200 OK
	if err != nil || resp.StatusCode != http.StatusOK {
		response.Message = "ERROR: The API" + apiNumber + " located on the VM" + vmNumber + " is not working"
		response.Connection = false
	} else {
		response.Message = "The API" + apiNumber + " located on the VM" + vmNumber + " is working"
		response.Connection = true
	}

	json.NewEncoder(w).Encode(response)
}

// 3. Endpoint: /api1/202500177/call-api2
func callApi2Handler(w http.ResponseWriter, r *http.Request) {
	targetURL := "http://" + ipAPI2 + "/health"
	checkOtherAPI(w, targetURL, "2", "2")
}

// 4. Endpoint: /api1/202500177/call-api3
func callApi3Handler(w http.ResponseWriter, r *http.Request) {
	targetURL := "http://" + ipAPI3 + "/health"
	checkOtherAPI(w, targetURL, "3", "3")
}

// --- FUNCIÓN PRINCIPAL ---
func main() {
	// Definimos todas las rutas que exige el proyecto
	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/api1/202500177/call-api2", callApi2Handler)
	http.HandleFunc("/api1/202500177/call-api3", callApi3Handler)

	fmt.Println("API 1 iniciada correctamente en el puerto 8080...")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Error al iniciar el servidor:", err)
	}
}
