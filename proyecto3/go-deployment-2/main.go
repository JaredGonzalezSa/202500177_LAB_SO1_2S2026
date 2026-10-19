package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"time"

	pb "mumn-k8s/proto"
	amqp "github.com/rabbitmq/amqp091-go"
	"google.golang.org/grpc"
)

// Estructura para transferir datos al Writer
type WarReport struct {
	Country         string `json:"country"`
	WarplanesInAir  int32  `json:"warplanes_in_air"`
	WarshipsInWater int32  `json:"warships_in_water"`
	Timestamp       string `json:"timestamp"`
}

// Servidor gRPC que implementa la interfaz
type server struct {
	pb.UnimplementedWarReportServiceServer
}

// Función remota invocada por el Go Deployment 1
func (s *server) SendReport(ctx context.Context, req *pb.WarReportRequest) (*pb.WarReportResponse, error) {
	fmt.Printf("[GO gRPC SERVER] Reporte recibido. País: %v\n", req.Country)

	// Extraer el nombre del país en texto (limpiando el prefijo autogenerado de Protobuf si lo hay)
	countryStr := req.Country.String()
	if countryStr == "countries_unknown" {
		countryStr = "UNKNOWN"
	}

	report := WarReport{
		Country:         countryStr,
		WarplanesInAir:  req.WarplanesInAir,
		WarshipsInWater: req.WarshipsInWater,
		Timestamp:       req.Timestamp,
	}

	// Reenviar al Contenedor 2 (RabbitMQ Writer) en el mismo Pod (localhost:8083)
	writerURL := "http://localhost:8083/write-rabbit"
	jsonData, _ := json.Marshal(report)
	resp, err := http.Post(writerURL, "application/json", bytes.NewBuffer(jsonData))

	if err != nil || resp.StatusCode != http.StatusOK {
		return &pb.WarReportResponse{Status: "Error enviando a Writer"}, err
	}

	return &pb.WarReportResponse{Status: "Recibido y encolado en RabbitMQ"}, nil
}

func main() {
	role := os.Getenv("ROLE")

	if role == "server" {
		// CONTENEDOR 1: gRPC SERVER
		lis, err := net.Listen("tcp", ":50051")
		if err != nil {
			log.Fatalf("Fallo al escuchar: %v", err)
		}

		s := grpc.NewServer()
		pb.RegisterWarReportServiceServer(s, &server{})
		fmt.Println("Iniciando Go Deployment 2 (Contenedor 1 - gRPC Server) en puerto 50051...")
		if err := s.Serve(lis); err != nil {
			log.Fatalf("Fallo en gRPC Server: %v", err)
		}

	} else if role == "writer" {
		// CONTENEDOR 2: RABBITMQ WRITER
		http.HandleFunc("/write-rabbit", func(w http.ResponseWriter, r *http.Request) {
			var report WarReport
			json.NewDecoder(r.Body).Decode(&report)

			rabbitURL := os.Getenv("RABBITMQ_URL")
			if rabbitURL == "" {
				rabbitURL = "amqp://guest:guest@rabbitmq-svc:5672/"
			}

			// Intentar conectar a RabbitMQ con reintentos
			var conn *amqp.Connection
			var err error
			for i := 0; i < 5; i++ {
				conn, err = amqp.Dial(rabbitURL)
				if err == nil {
					break
				}
				time.Sleep(1 * time.Second)
			}
			if err != nil {
				http.Error(w, "Fallo al conectar a RabbitMQ", http.StatusInternalServerError)
				return
			}
			defer conn.Close()

			ch, err := conn.Channel()
			if err != nil {
				http.Error(w, "Fallo al abrir canal", http.StatusInternalServerError)
				return
			}
			defer ch.Close()

			q, err := ch.QueueDeclare("mumn_queue", true, false, false, false, nil)
			if err != nil {
				http.Error(w, "Fallo al declarar cola", http.StatusInternalServerError)
				return
			}

			jsonData, _ := json.Marshal(report)
			err = ch.PublishWithContext(context.Background(), "", q.Name, false, false, amqp.Publishing{
				ContentType: "application/json",
				Body:        jsonData,
			})

			if err != nil {
				http.Error(w, "Fallo al publicar mensaje", http.StatusInternalServerError)
				return
			}

			fmt.Printf("[RABBITMQ WRITER] Mensaje publicado en cola 'mumn_queue': %s\n", string(jsonData))
			w.WriteHeader(http.StatusOK)
		})

		fmt.Println("Iniciando Go Deployment 2 (Contenedor 2 - RabbitMQ Writer) en puerto 8083...")
		log.Fatal(http.ListenAndServe(":8083", nil))
	} else {
		log.Fatal("ERROR: La variable ROLE debe ser 'server' o 'writer'")
	}
}