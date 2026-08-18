package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

var ipAPI1 = "192.168.122.2:8080" // API 1 está en la VM1
var ipAPI2 = "192.168.122.2:8081" // API 2 está en la VM1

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

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	response := HealthResponse{
		Status:    "UP",
		Message:   "API3 is Ready",
		Timestamp: time.Now().Format(time.RFC3339),
		VM:        2, // La API 3 vive en la VM2
		Carnet:    "202500177",
	}
	json.NewEncoder(w).Encode(response)
}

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

func callApi1Handler(w http.ResponseWriter, r *http.Request) {
	targetURL := "http://" + ipAPI1 + "/health"
	checkOtherAPI(w, targetURL, "1", "1") // Llama a la API 1 en VM 1
}

func callApi2Handler(w http.ResponseWriter, r *http.Request) {
	targetURL := "http://" + ipAPI2 + "/health"
	checkOtherAPI(w, targetURL, "2", "1") // Llama a la API 2 en VM 1
}

func main() {
	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/api3/202500177/call-api1", callApi1Handler)
	http.HandleFunc("/api3/202500177/call-api2", callApi2Handler)

	fmt.Println("API 3 iniciada correctamente en el puerto 8082...")
	err := http.ListenAndServe(":8082", nil)
	if err != nil {
		fmt.Println("Error al iniciar el servidor:", err)
	}
}
