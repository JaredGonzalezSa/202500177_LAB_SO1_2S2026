package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strconv"
	"sync"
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

	var (
		statMu        sync.Mutex
		maxPlanes     int32 = 0
		minPlanes     int32 = 999
		maxShips      int32 = 0
		minShips      int32 = 999
		modePlanes    int32 = 0
		modeShips     int32 = 0
		bestPlaneFreq int   = 0
		bestShipFreq  int   = 0
		planeFreq           = make(map[int32]int)
		shipFreq            = make(map[int32]int)
	)

	// Inicializar estadísticas previas desde Valkey si existen
	ctxInit := context.Background()
	if val, err := valkeyClient.Do(ctxInit, valkeyClient.B().Hget().Key("global_stats").Field("max_warplanes").Build()).ToString(); err == nil {
		if v, e := strconv.Atoi(val); e == nil {
			maxPlanes = int32(v)
		}
	}
	if val, err := valkeyClient.Do(ctxInit, valkeyClient.B().Hget().Key("global_stats").Field("min_warplanes").Build()).ToString(); err == nil {
		if v, e := strconv.Atoi(val); e == nil {
			minPlanes = int32(v)
		}
	}
	if val, err := valkeyClient.Do(ctxInit, valkeyClient.B().Hget().Key("global_stats").Field("max_warships").Build()).ToString(); err == nil {
		if v, e := strconv.Atoi(val); e == nil {
			maxShips = int32(v)
		}
	}
	if val, err := valkeyClient.Do(ctxInit, valkeyClient.B().Hget().Key("global_stats").Field("min_warships").Build()).ToString(); err == nil {
		if v, e := strconv.Atoi(val); e == nil {
			minShips = int32(v)
		}
	}
	if val, err := valkeyClient.Do(ctxInit, valkeyClient.B().Hget().Key("global_stats").Field("mode_warplanes").Build()).ToString(); err == nil {
		if v, e := strconv.Atoi(val); e == nil {
			modePlanes = int32(v)
		}
	}
	if val, err := valkeyClient.Do(ctxInit, valkeyClient.B().Hget().Key("global_stats").Field("mode_warships").Build()).ToString(); err == nil {
		if v, e := strconv.Atoi(val); e == nil {
			modeShips = int32(v)
		}
	}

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

			// Guardar datos agregados en Valkey
			
			// a) Totales globales
			valkeyClient.Do(ctx, valkeyClient.B().Hincrby().Key("global_stats").Field("total_warplanes").Increment(int64(report.WarplanesInAir)).Build())
			valkeyClient.Do(ctx, valkeyClient.B().Hincrby().Key("global_stats").Field("total_warships").Increment(int64(report.WarshipsInWater)).Build())
			valkeyClient.Do(ctx, valkeyClient.B().Hincrby().Key("global_stats").Field("total_reports").Increment(1).Build())
			valkeyClient.Do(ctx, valkeyClient.B().Hincrby().Key("reports_by_country").Field(report.Country).Increment(1).Build())

			// b) Contadores por país y ordenados
			valkeyClient.Do(ctx, valkeyClient.B().Zincrby().Key("top_warplanes_country").Increment(float64(report.WarplanesInAir)).Member(report.Country).Build())
			valkeyClient.Do(ctx, valkeyClient.B().Zincrby().Key("top_warships_country").Increment(float64(report.WarshipsInWater)).Member(report.Country).Build())
			valkeyClient.Do(ctx, valkeyClient.B().Zincrby().Key("warplanes_value_frequency").Increment(1).Member(fmt.Sprint(report.WarplanesInAir)).Build())
			valkeyClient.Do(ctx, valkeyClient.B().Zincrby().Key("warships_value_frequency").Increment(1).Member(fmt.Sprint(report.WarshipsInWater)).Build())
			valkeyClient.Do(ctx, valkeyClient.B().Zadd().Key("observed_warplanes").ScoreMember().ScoreMember(float64(report.WarplanesInAir), fmt.Sprint(report.WarplanesInAir)).Build())
			valkeyClient.Do(ctx, valkeyClient.B().Zadd().Key("observed_warships").ScoreMember().ScoreMember(float64(report.WarshipsInWater), fmt.Sprint(report.WarshipsInWater)).Build())

			// c) Actualizar Max, Min y Moda en global_stats para visualización directa en Grafana
			statMu.Lock()
			if report.WarplanesInAir > maxPlanes {
				maxPlanes = report.WarplanesInAir
				valkeyClient.Do(ctx, valkeyClient.B().Hset().Key("global_stats").FieldValue().FieldValue("max_warplanes", fmt.Sprint(maxPlanes)).Build())
			}
			if report.WarplanesInAir < minPlanes {
				minPlanes = report.WarplanesInAir
				valkeyClient.Do(ctx, valkeyClient.B().Hset().Key("global_stats").FieldValue().FieldValue("min_warplanes", fmt.Sprint(minPlanes)).Build())
			}
			if report.WarshipsInWater > maxShips {
				maxShips = report.WarshipsInWater
				valkeyClient.Do(ctx, valkeyClient.B().Hset().Key("global_stats").FieldValue().FieldValue("max_warships", fmt.Sprint(maxShips)).Build())
			}
			if report.WarshipsInWater < minShips {
				minShips = report.WarshipsInWater
				valkeyClient.Do(ctx, valkeyClient.B().Hset().Key("global_stats").FieldValue().FieldValue("min_warships", fmt.Sprint(minShips)).Build())
			}

			planeFreq[report.WarplanesInAir]++
			if planeFreq[report.WarplanesInAir] > bestPlaneFreq {
				bestPlaneFreq = planeFreq[report.WarplanesInAir]
				modePlanes = report.WarplanesInAir
				valkeyClient.Do(ctx, valkeyClient.B().Hset().Key("global_stats").FieldValue().FieldValue("mode_warplanes", fmt.Sprint(modePlanes)).Build())
			}

			shipFreq[report.WarshipsInWater]++
			if shipFreq[report.WarshipsInWater] > bestShipFreq {
				bestShipFreq = shipFreq[report.WarshipsInWater]
				modeShips = report.WarshipsInWater
				valkeyClient.Do(ctx, valkeyClient.B().Hset().Key("global_stats").FieldValue().FieldValue("mode_warships", fmt.Sprint(modeShips)).Build())
			}
			statMu.Unlock()

			// d) Serie temporal (campos numéricos planes y ships para gráfica temporal, más data)
			logEntry := fmt.Sprintf("%d|%d", report.WarplanesInAir, report.WarshipsInWater)
			valkeyClient.Do(ctx, valkeyClient.B().Xadd().Key("reports_stream_"+report.Country).Id("*").
				FieldValue().
				FieldValue("planes", fmt.Sprint(report.WarplanesInAir)).
				FieldValue("ships", fmt.Sprint(report.WarshipsInWater)).
				FieldValue("data", logEntry).
				Build())
		}
	}()

	<-forever
}