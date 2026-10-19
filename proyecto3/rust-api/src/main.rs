use actix_web::{get, post, web, App, HttpResponse, HttpServer, Responder};
use serde::{Deserialize, Serialize};
use std::env;

// Estructura exacta del JSON definida en la sección 4.3.1 del enunciado
#[derive(Debug, Serialize, Deserialize, Clone)]
struct WarReport {
    country: String,
    warplanes_in_air: i32,
    warships_in_water: i32,
    timestamp: String,
}

// Endpoint de salud para verificar que el pod está vivo
#[get("/health")]
async fn health() -> impl Responder {
    HttpResponse::Ok().json(serde_json::json!({"status": "API Rust operativa"}))
}

// Ruta principal obligatoria para el flujo gRPC (/grpc-202500177)
#[post("/grpc-202500177")]
async fn handle_grpc_route(
    report: web::Json<WarReport>,
    client: web::Data<reqwest::Client>,
) -> impl Responder {
    let go_service_url = env::var("GO_CLIENT_URL")
        .unwrap_or_else(|_| "http://go-deployment-1-svc:8081/report".to_string());

    println!(
        "[API-RUST -> FLUJO gRPC] Reporte recibido: País={} | Aviones={} | Barcos={} | Fecha={}",
        report.country, report.warplanes_in_air, report.warships_in_water, report.timestamp
    );

    match client.post(&go_service_url).json(&*report).send().await {
        Ok(resp) if resp.status().is_success() => {
            HttpResponse::Ok().json(serde_json::json!({
                "status": "Enviado a Go Deployment 1 (gRPC Client)",
                "country": report.country
            }))
        }
        Ok(resp) => {
            eprintln!("[API-RUST] Error desde Go Deployment 1: {}", resp.status());
            HttpResponse::BadGateway().json(serde_json::json!({
                "error": format!("Go Deployment 1 respondió con estado {}", resp.status())
            }))
        }
        Err(err) => {
            eprintln!("[API-RUST] Fallo de conexión hacia Go Deployment 1: {}", err);
            HttpResponse::InternalServerError().json(serde_json::json!({
                "error": "No se pudo conectar con Go Deployment 1"
            }))
        }
    }
}

// Ruta opcional para puntos extra con Dapr (/dapr-202500177)
#[post("/dapr-202500177")]
async fn handle_dapr_route(
    report: web::Json<WarReport>,
    client: web::Data<reqwest::Client>,
) -> impl Responder {
    let dapr_service_url = env::var("DAPR_PUBLISHER_URL")
        .unwrap_or_else(|_| "http://go-dapr-publisher-svc:8085/dapr-report".to_string());

    println!(
        "[API-RUST -> FLUJO DAPR] Reporte recibido: País={} | Aviones={} | Barcos={} | Fecha={}",
        report.country, report.warplanes_in_air, report.warships_in_water, report.timestamp
    );

    match client.post(&dapr_service_url).json(&*report).send().await {
        Ok(resp) if resp.status().is_success() => {
            HttpResponse::Ok().json(serde_json::json!({
                "status": "Enviado al flujo Dapr",
                "country": report.country
            }))
        }
        Ok(resp) => HttpResponse::BadGateway().json(serde_json::json!({
            "error": format!("Servicio Dapr respondió con {}", resp.status())
        })),
        Err(err) => {
            eprintln!("[API-RUST] Fallo de conexión hacia Dapr Publisher: {}", err);
            HttpResponse::InternalServerError().json(serde_json::json!({
                "error": "No se pudo conectar con el servicio Dapr"
            }))
        }
    }
}

#[actix_web::main]
async fn main() -> std::io::Result<()> {
    let port = env::var("PORT").unwrap_or_else(|_| "8080".to_string());
    let bind_addr = format!("0.0.0.0:{}", port);
    println!("Iniciando API REST en Rust en {}", bind_addr);

    let http_client = reqwest::Client::new();

    HttpServer::new(move || {
        App::new()
            .app_data(web::Data::new(http_client.clone()))
            .service(health)
            .service(handle_grpc_route)
            .service(handle_dapr_route)
    })
    .bind(&bind_addr)?
    .run()
    .await
}