package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	pb "mumn-k8s/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// Estructura para procesar el JSON entrante
type WarReport struct {
	Country         string `json:"country"`
	WarplanesInAir  int32  `json:"warplanes_in_air"`
	WarshipsInWater int32  `json:"warships_in_water"`
	Timestamp       string `json:"timestamp"`
}

func main() {
	role := os.Getenv("ROLE")

	if role == "rest" {
		// CONTENEDOR 1: API REST (Recibe de Rust)
		http.HandleFunc("/report", func(w http.ResponseWriter, r *http.Request) {
			var report WarReport
			if err := json.NewDecoder(r.Body).Decode(&report); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}

			fmt.Printf("[GO API REST] Recibido: País=%s | Aviones=%d | Barcos=%d\n", report.Country, report.WarplanesInAir, report.WarshipsInWater)

			// Reenviar al Contenedor 2 (gRPC Client) que está en el mismo Pod (localhost:8082)
			clientURL := "http://localhost:8082/grpc-forward"
			jsonData, _ := json.Marshal(report)
			resp, err := http.Post(clientURL, "application/json", bytes.NewBuffer(jsonData))
			
			if err != nil || resp.StatusCode != http.StatusOK {
				http.Error(w, "Error enviando reporte a gRPC Client local", http.StatusInternalServerError)
				return
			}

			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"status": "Reporte transferido a gRPC Client"}`))
		})

		fmt.Println("Iniciando Go Deployment 1 (Contenedor 1 - API REST) en puerto 8081...")
		log.Fatal(http.ListenAndServe(":8081", nil))

	} else if role == "client" {
		// CONTENEDOR 2: gRPC CLIENT (Se conecta al Deployment 2)
		http.HandleFunc("/grpc-forward", func(w http.ResponseWriter, r *http.Request) {
			var report WarReport
			json.NewDecoder(r.Body).Decode(&report)

			fmt.Printf("[GO gRPC CLIENT] Preparando envío gRPC de país: %s\n", report.Country)

			serverAddr := os.Getenv("GRPC_SERVER_ADDR")
			if serverAddr == "" {
				serverAddr = "go-deployment-2-svc:50051"
			}

			// Conexión gRPC
			conn, err := grpc.NewClient(serverAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
			if err != nil {
				http.Error(w, "Fallo al conectar con gRPC Server", http.StatusInternalServerError)
				return
			}
			defer conn.Close()

			client := pb.NewWarReportServiceClient(conn)

			// Mapear el país en texto al Enum requerido por Protobuf
			countryEnum := pb.Countries_countries_unknown
			switch strings.ToUpper(report.Country) {
			case "USA": countryEnum = pb.Countries_usa
			case "RUS": countryEnum = pb.Countries_rus
			case "CHN": countryEnum = pb.Countries_chn
			case "ESP": countryEnum = pb.Countries_esp
			case "GTM": countryEnum = pb.Countries_gtm
			}

			req := &pb.WarReportRequest{
				Country:         countryEnum,
				WarplanesInAir:  report.WarplanesInAir,
				WarshipsInWater: report.WarshipsInWater,
				Timestamp:       report.Timestamp,
			}

			ctx, cancel := context.WithTimeout(context.Background(), time.Second*2)
			defer cancel()

			// Ejecutar la función remota gRPC
			_, err = client.SendReport(ctx, req)
			if err != nil {
				fmt.Printf("[Error gRPC] %v\n", err)
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			w.WriteHeader(http.StatusOK)
		})

		fmt.Println("Iniciando Go Deployment 1 (Contenedor 2 - gRPC Client) en puerto 8082...")
		log.Fatal(http.ListenAndServe(":8082", nil))
	} else {
		log.Fatal("ERROR: La variable ROLE debe ser 'rest' o 'client'")
	}
}