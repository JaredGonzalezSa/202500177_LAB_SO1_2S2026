package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// Puertos locales para las pruebas (luego se cambiarán por las IPs de las VMs)
var ipAPI1 = "192.168.122.2:8080" // API 1 está en la misma VM1
var ipAPI3 = "192.168.122.173:8082" // API 3 está en la VM2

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

// 1. Endpoint: /health
func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	response := HealthResponse{
		Status:    "UP",
		Message:   "API2 is Ready",
		Timestamp: time.Now().Format(time.RFC3339),
		VM:        1, // La API 2 vive en la VM1
		Carnet:    "202500177",
	}
	json.NewEncoder(w).Encode(response)
}

// 2. Lógica para consultar otras APIs
func checkOtherAPI(w http.ResponseWriter, targetURL string, apiNumber string, vmNumber string) {
	w.Header().Set("Content-Type", "application/json")

	client := http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get(targetURL)

	response := CallResponse{
		ApiName: "API" + apiNumber,
		Carnet:  "202500177",
	}

	if err != nil || resp.StatusCode != http.StatusOK {
		response.Message = "ERROR: The API" + apiNumber + " located on the VM" + vmNumber + " is not working"
		response.Connection = false
	} else {
		response.Message = "The API" + apiNumber + " located on the VM" + vmNumber + " is working"
		response.Connection = true
	}

	json.NewEncoder(w).Encode(response)
}

// 3. Endpoint: /api2/202500177/call-api1
func callApi1Handler(w http.ResponseWriter, r *http.Request) {
	targetURL := "http://" + ipAPI1 + "/health"
	checkOtherAPI(w, targetURL, "1", "1") // Llama a la API 1 en VM 1
}

// 4. Endpoint: /api2/202500177/call-api3
func callApi3Handler(w http.ResponseWriter, r *http.Request) {
	targetURL := "http://" + ipAPI3 + "/health"
	checkOtherAPI(w, targetURL, "3", "2") // Llama a la API 3 en VM 2
}

func main() {
	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/api2/202500177/call-api1", callApi1Handler)
	http.HandleFunc("/api2/202500177/call-api3", callApi3Handler)

	fmt.Println("API 2 iniciada correctamente en el puerto 8081...")
	err := http.ListenAndServe(":8081", nil)
	if err != nil {
		fmt.Println("Error al iniciar el servidor:", err)
	}
}
