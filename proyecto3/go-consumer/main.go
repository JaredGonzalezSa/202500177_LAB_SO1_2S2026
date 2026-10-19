package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/valkey-io/valkey-go"
)

type WarReport struct {
	Country         string `json:"country"`
	WarplanesInAir  int32  `json:"warplanes_in_air"`
	WarshipsInWater int32  `json:"warships_in_water"`
	Timestamp       string `json:"timestamp"`
}

func main() {
	fmt.Println("Iniciando Go Consumer (RabbitMQ -> Valkey)...")

	rabbitURL := os.Getenv("RABBITMQ_URL")
	if rabbitURL == "" {
		rabbitURL = "amqp://guest:guest@rabbitmq-svc:5672/"
	}

	valkeyHost := os.Getenv("VALKEY_HOST")
	if valkeyHost == "" {
		valkeyHost = "valkey-db-valkey-svc:6379" // El Service que creó el Operador
	}

	// 1. Conectar a Valkey
	valkeyClient, err := valkey.NewClient(valkey.ClientOption{InitAddress: []string{valkeyHost}})
	if err != nil {
		log.Fatalf("Error conectando a Valkey: %v", err)
	}
	defer valkeyClient.Close()
	fmt.Println("Conectado a Valkey exitosamente.")

	// 2. Conectar a RabbitMQ (con reintentos)
	var conn *amqp.Connection
	for i := 0; i < 5; i++ {
		conn, err = amqp.Dial(rabbitURL)
		if err == nil {
			break
		}
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		log.Fatalf("Error conectando a RabbitMQ: %v", err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("Error abriendo canal RabbitMQ: %v", err)
	}
	defer ch.Close()

	// Asegurarnos de que la cola exista antes de leer
	q, err := ch.QueueDeclare("mumn_queue", true, false, false, false, nil)
	if err != nil {
		log.Fatalf("Error declarando la cola: %v", err)
	}

	// 3. Empezar a consumir mensajes
	msgs, err := ch.Consume(q.Name, "", true, false, false, false, nil)
	if err != nil {
		log.Fatalf("Error registrando el consumidor: %v", err)
	}

	fmt.Println("Esperando reportes militares en RabbitMQ...")
	forever := make(chan bool)

	go func() {
		ctx := context.Background()
		for d := range msgs {
			var report WarReport
			if err := json.Unmarshal(d.Body, &report); err != nil {
				fmt.Printf("Error decodificando mensaje: %v\n", err)
				continue
			}

			fmt.Printf("[CONSUMER] Procesando reporte de %s: %d aviones, %d barcos\n",
				report.Country, report.WarplanesInAir, report.WarshipsInWater)

			// Guardar datos agregados en Valkey (usamos hashes y listas para que Grafana pueda leerlos fácil)
			
			// a) Total de aviones y barcos globales (para Máximos y Mínimos)
			valkeyClient.Do(ctx, valkeyClient.B().Hincrby().Key("global_stats").Field("total_warplanes").Increment(int64(report.WarplanesInAir)).Build())
			valkeyClient.Do(ctx, valkeyClient.B().Hincrby().Key("global_stats").Field("total_warships").Increment(int64(report.WarshipsInWater)).Build())

			// b) Contadores por país (Para el Top 5)
			valkeyClient.Do(ctx, valkeyClient.B().Zincrby().Key("top_warplanes_country").Increment(float64(report.WarplanesInAir)).Member(report.Country).Build())
			valkeyClient.Do(ctx, valkeyClient.B().Zincrby().Key("top_warships_country").Increment(float64(report.WarshipsInWater)).Member(report.Country).Build())

			// c) Serie temporal cruda (ideal para la gráfica del dashboard)
			logEntry := fmt.Sprintf("%d|%d", report.WarplanesInAir, report.WarshipsInWater)
			valkeyClient.Do(ctx, valkeyClient.B().Xadd().Key("reports_stream_"+report.Country).Id("*").FieldValue().FieldValue("data", logEntry).Build())
		}
	}()

	<-forever
}