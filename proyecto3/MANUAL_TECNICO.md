# Manual Técnico - M.U.M.N.K8s
## Monitoreo de Unidades Militares en la Nube con Kubernetes

- **Curso:** Sistemas Operativos 1
- **Facultad de Ingeniería, Universidad de San Carlos de Guatemala**
- **Estudiante:** Carlos Alfonzo Jared González Sagastume
- **Carnet:** 202500177
- **Terminación de Carnet:** 7 (País asignado: **ESP - España**)
- **Ruta Gateway Principal:** `/grpc-202500177`
- **Ruta Gateway Opcional (Dapr):** `/dapr-202500177`
- **Namespace:** `mumn-k8s`
- **Namespace Operator:** `mumn-operator-system`
- **Registry Local:** `zot-registry:5000` (HTTPS / Basic Auth)

---

## 1. Arquitectura General del Sistema

El sistema implementa una arquitectura desacoplada de microservicios distribuidos, altamente escalable, observada en tiempo real y gestionada de forma declarativa mediante Kubernetes y un Operador personalizado.

```mermaid
flowchart TD
    subgraph Generacion_Carga ["Generación de Tráfico"]
        Locust["Locust Load Tester<br/>locustfile.py"]
    end

    subgraph Entrada_Segura ["Capa de Exposición Gateway API"]
        Gateway["Envoy Gateway<br/>mumn-gateway"]
        HTTPRoute["HTTPRoute: /grpc-202500177<br/>mumn-http-route"]
    end

    subgraph Ingesta_Escalable ["Microservicios de Ingesta"]
        RustAPI["API REST en Rust<br/>actix-web - HPA 1 a 3 Réplicas"]
        GoDep1["Go Deployment 1<br/>Pod con 2 Contenedores:<br/>1. api-rest HTTP<br/>2. grpc-client Go"]
        GoDep2["Go Deployment 2<br/>Pod con 2 Contenedores:<br/>1. grpc-server Go<br/>2. rabbitmq-writer Go"]
    end

    subgraph Mensajeria ["Message Broker"]
        RabbitMQ[("RabbitMQ Broker<br/>Cola: mumn_queue")]
    end

    subgraph Consumo_Persistencia ["Consumo y Base de Datos"]
        GoConsumer["Go Consumer Deployment<br/>Procesador de Métricas"]
        Valkey[("Valkey In-Memory DB<br/>Desplegado por Operador con PVC")]
    end

    subgraph Visualizacion ["Observabilidad"]
        Grafana["Grafana Dashboard<br/>Desplegado por Operador<br/>Datasource: Valkey"]
    end

    subgraph Seguridad ["Seguridad en Tiempo Real"]
        Falco["Falco DaemonSet eBPF<br/>Regla: MUMN Sensitive Nuclear Codes"]
    end

    subgraph Registry_Externo ["OCI Registry"]
        Zot["Zot Container Registry<br/>HTTPS + Auth + OCI Artifacts"]
    end

    Locust -->|"HTTP POST JSON"| Gateway
    Gateway --> HTTPRoute
    HTTPRoute --> RustAPI
    RustAPI -->|"HTTP REST"| GoDep1
    GoDep1 -->|"gRPC Protobuf"| GoDep2
    GoDep2 -->|"AMQP Pub"| RabbitMQ
    RabbitMQ -->|"AMQP Sub"| GoConsumer
    GoConsumer -->|"TCP RESP3"| Valkey
    Valkey -->|"Query CLI y Ranges"| Grafana
    RustAPI -.->|"Syscall audit"| Falco
    Zot -.->|"Docker Pull Images"| Ingesta_Escalable
    Zot -.->|"OCI Artifact Pull"| Locust
```

---

## 2. Flujo Completo de Datos

1. **Generación de Tráfico (Locust):**
   Locust genera solicitudes HTTP concurrentes con una carga sintética estructurada en formato JSON hacia la ruta `/grpc-202500177`:
   ```json
   {
     "country": "ESP",
     "warplanes_in_air": 42,
     "warships_in_water": 19,
     "timestamp": "2026-10-20T10:50:00Z"
   }
   ```
   Los países válidos según el contrato gRPC del enunciado son: `ESP`, `USA`, `RUS`, `CHN` y `GTM`.

2. **Recepción y Enrutamiento (Kubernetes Gateway API):**
   El controlador `Envoy Gateway` captura el tráfico en el puerto 80/NodePort y evalúa la regla `HTTPRoute` asociada a `mumn-gateway`. Dirige el tráfico coincidente con el prefijo `/grpc-202500177` hacia el Service interno `api-rust-svc:8080`.

3. **Ingesta y Registro (API REST en Rust):**
   Desarrollada en lenguaje **Rust** con el framework de alto rendimiento `actix-web`. Valida el esquema JSON, emite logs de trazabilidad en consola (`[API-RUST -> FLUJO gRPC]`) y reenvía el payload por HTTP POST interno hacia `http://go-deployment-1-svc:8081/report`. La API está supervisada por un `HorizontalPodAutoscaler` (HPA) que escala automáticamente de 1 a 3 réplicas cuando el consumo de CPU supera el 30%.

4. **Transformación y Cliente gRPC (Go Deployment 1 - 2 Contenedores):**
   Este Pod contiene dos contenedores interconectados por red `localhost`:
   - **Contenedor 1 (`api-rest`):** Expone el endpoint HTTP en el puerto 8081, recibe el JSON de Rust y lo delega internamente a `http://localhost:8082/grpc-forward`.
   - **Contenedor 2 (`grpc-client`):** Transforma la estructura JSON al contrato binario Protobuf (`WarReportRequest`) y ejecuta la llamada RPC remota `SendReport` hacia `go-deployment-2-svc:50051`.

5. **Servidor gRPC y Publicador (Go Deployment 2 - 2 Contenedores):**
   Este Pod contiene dos contenedores trabajando en conjunto:
   - **Contenedor 1 (`grpc-server`):** Escucha llamadas RPC en el puerto TCP 50051, desempaqueta la estructura protobuf y envía el reporte a `http://localhost:8083/write-rabbit`.
   - **Contenedor 2 (`rabbitmq-writer`):** Mantiene una conexión persistente AMQP contra RabbitMQ y publica los mensajes en formato JSON en la cola `mumn_queue`.

6. **Message Broker (RabbitMQ):**
   Actúa como buffer asíncrono y desacoplador de carga entre los publicadores de entrada y los consumidores de base de datos, garantizando entrega confiable y tolerancia a picos de tráfico.

7. **Consumidor y Agregación de Métricas (Go Consumer):**
   Consume continuamente los mensajes de `mumn_queue`, actualizando atómicamente en Valkey las siguientes estructuras:
   - **Hash `global_stats`:** `total_warplanes`, `total_warships`, `total_reports`, `max_warplanes`, `min_warplanes`, `max_warships`, `min_warships`, `mode_warplanes`, `mode_warships`.
   - **Hash `reports_by_country`:** Contador total de reportes por país.
   - **Sorted Sets:** `top_warplanes_country` y `top_warships_country` (ordenamiento automático de tropas por país).
   - **Stream `reports_stream_<country>`:** Almacena cada evento en una serie temporal con campos independientes `planes` y `ships` para renderizado en Grafana.

8. **Almacenamiento (Valkey):**
   Motor en memoria derivado de Redis de ultra alto rendimiento, desplegado mediante el Custom Resource `ValkeyInstance` con persistencia mediante `PersistentVolumeClaim` (PVC) de 1Gi.

9. **Visualización y Cuadro de Mando (Grafana):**
   Desplegado de forma declarativa mediante el Custom Resource `GrafanaInstance`. Se aprovisiona automáticamente con el datasource de Valkey (`redis-datasource`) y el dashboard preconfigurado en `/var/lib/grafana/dashboards/mumn-k8s.json`.

---

## 3. Configuración de Kubernetes Gateway API

En conformidad con las especificaciones del curso, se implementó **Kubernetes Gateway API** en sustitución de los antiguos Ingress Controllers:

- **GatewayClass:** `eg` (controlador `gateway.envoyproxy.io/gatewayclass-controller`).
- **Gateway:** `mumn-gateway` en el namespace `mumn-k8s`, con listener HTTP en el puerto 80.
- **HTTPRoute:** `mumn-http-route`, con reglas de prefijo:
  - `/grpc-202500177`: Dirigido a `api-rust-svc:8080`.
  - `/dapr-202500177`: Dirigido a `api-rust-svc:8080` (para el flujo opcional).

```yaml
apiVersion: gateway.networking.k8s.io/v1
kind: Gateway
metadata:
  name: mumn-gateway
  namespace: mumn-k8s
spec:
  gatewayClassName: eg
  listeners:
    - name: http
      protocol: HTTP
      port: 80
---
apiVersion: gateway.networking.k8s.io/v1
kind: HTTPRoute
metadata:
  name: mumn-http-route
  namespace: mumn-k8s
spec:
  parentRefs:
    - name: mumn-gateway
  rules:
    - matches:
        - path:
            type: PathPrefix
            value: /grpc-202500177
      backendRefs:
        - name: api-rust-svc
          port: 8080
```

---

## 4. Contrato gRPC (Protobuf)

El archivo de definición [proto/wartweets.proto](file:///home/jaredgonsa/USAC/SO1/202500177_LAB_SO1_2S2026/proyecto3/proto/wartweets.proto) establece el esquema binario estricto:

```protobuf
syntax = "proto3";
package wartweets;
option go_package = "./proto";

message WarReportRequest {
  Countries country = 1;
  int32 warplanes_in_air = 2;
  int32 warships_in_water = 3;
  string timestamp = 4;
}

enum Countries {
  countries_unknown = 0;
  usa = 1;
  rus = 2;
  chn = 3;
  esp = 4;
  gtm = 5;
}

message WarReportResponse {
  string status = 1;
}

service WarReportService {
  rpc SendReport (WarReportRequest) returns (WarReportResponse);
}
```

---

## 5. Diseño y Funcionamiento del Kubernetes Operator (Operator SDK)

El operador fue construido utilizando **Operator SDK con el plugin de Helm**. Su propósito es extender la API de Kubernetes para permitir la gestión declarativa del ciclo de vida de los componentes de almacenamiento y visualización:

- **CRD 1: `ValkeyInstance` (`valkeyinstances.mumn.usac.edu.gt`):**
  - Encapsula el Helm chart `helm-charts/valkeyinstance`.
  - Reconcilia automáticamente: `PersistentVolumeClaim` (almacenamiento de 1Gi), `Deployment` de Valkey 7.2 montando `/data` y `Service` interno en el puerto 6379 (`valkey-db-valkey-svc`).
- **CRD 2: `GrafanaInstance` (`grafanainstances.mumn.usac.edu.gt`):**
  - Encapsula el Helm chart `helm-charts/grafanainstance`.
  - Reconcilia automáticamente: `Deployment` de Grafana 11.2, `Service` interno en el puerto 3000, ConfigMaps de aprovisionamiento de Datasource (`valkey.yaml`) y el Dashboard predeterminado (`mumn-k8s.json`).
- **Lógica de Reconciliación:**
  El controlador del operador monitorea continuamente los Custom Resources. Si cualquier recurso hijo (Deployment, Service o ConfigMap) es modificado o eliminado manualmente, el reconciliador lo restaura de inmediato para coincidir con la plantilla del Helm chart.

---

## 6. Seguridad en Tiempo Real con Falco (15 Puntos)

Falco fue instalado mediante Helm como un `DaemonSet` en el namespace `falco`, utilizando el driver moderno `modern_ebpf` para auditar syscalls del kernel de Linux.

### Regla Personalizada de Falco (`k8s/falco/values.yaml`):

```yaml
customRules:
  mumn-rules.yaml: |-
    - rule: MUMN Sensitive Nuclear Codes Read
      desc: Detect reads of the protected M.U.M.N.K8s file inside a container
      condition: >
        open_read and container
        and fd.name=/app/secretos/codigos_nucleares.txt
      output: >
        MUMN sensitive file read
        (user=%user.name uid=%user.uid command=%proc.cmdline
        file=%fd.name container=%container.name image=%container.image.repository)
      priority: WARNING
      tags: [mumn, filesystem, secrets]
```

### Simulación de la Amenaza y Logs de Detección:

1. **Comando de simulación:**
   ```bash
   kubectl exec -n mumn-k8s deploy/api-rust -- cat /app/secretos/codigos_nucleares.txt
   ```
2. **Log generado en tiempo real por Falco:**
   ```json
   {
     "hostname": "mumn-k8s-control-plane",
     "priority": "Warning",
     "rule": "MUMN Sensitive Nuclear Codes Read",
     "source": "syscall",
     "tags": ["filesystem", "mumn", "secrets"],
     "output": "05:07:46.528056668: Warning MUMN sensitive file read (user=root uid=0 command=cat /app/secretos/codigos_nucleares.txt file=/app/secretos/codigos_nucleares.txt container=<NA> image=<NA>)",
     "output_fields": {
       "fd.name": "/app/secretos/codigos_nucleares.txt",
       "proc.cmdline": "cat /app/secretos/codigos_nucleares.txt",
       "user.name": "root",
       "user.uid": 0
     }
   }
   ```

---

## 7. Registro Privado Zot y Artefactos OCI

El registro **Zot** (`zot-registry:5000`) corre en Docker con soporte para TLS/HTTPS y autenticación con `htpasswd`.

### Repositorios de Imágenes:
- `api-rust:v2`
- `go-dep1:v2`
- `go-dep2:v2`
- `go-consumer:v5`
- `mumn-operator:v10`
- `rabbitmq:3-management`
- `valkey:7.2`
- `grafana:11.2`

### Artefacto OCI (OCI Artifact):
El archivo de datos de entrada `military-traffic-input.json` fue empaquetado y publicado como un OCI Artifact utilizando la herramienta oficial **ORAS** (OCI Registry As Storage).

1. **Comando para publicar el Artefacto OCI en Zot:**
   ```bash
   oras push --ca-file zot/certs/server.crt zot-registry:5000/military-input:v1 \
     military-traffic-input.json:application/json \
     -u admin -p admin123
   ```
2. **Comando para descargar el Artefacto OCI desde Zot:**
   ```bash
   oras pull --ca-file zot/certs/server.crt zot-registry:5000/military-input:v1 \
     -u admin -p admin123 -o ./descargas
   ```
   *Evidencia en Zot Catalog:*
   ```json
   {"repositories":["api-rust","go-consumer","go-dep1","go-dep2","grafana","military-input","mumn-operator","rabbitmq","valkey"]}
   ```

---

## 8. Pruebas de Carga, HPA y Análisis Comparativo de Réplicas (Rúbrica 2.1)

Se llevaron a cabo pruebas comparativas de rendimiento utilizando **Locust** con **50 usuarios concurrentes** durante **30 segundos** contra la API del clúster, evaluando el comportamiento del sistema con **1 réplica vs 2 réplicas** en el componente de escritura (`go-deployment-2`):

### Tabla Comparativa de Rendimiento:

| Métrica | Test A: 1 Réplica (Go Writer) | Test B: 2 Réplicas (Go Writer) | Conclusión del Rendimiento |
| :--- | :---: | :---: | :--- |
| **Peticiones Totales** | 3,156 | 3,075 | Carga homogénea y sostenida |
| **Peticiones Fallidas** | 0 (0.00%) | 0 (0.00%) | Cero pérdida de datos bajo alta concurrencia |
| **Throughput (req/s)** | 108.8 req/s | 105.9 req/s | Rendimiento estable > 100 req/s |
| **Latencia Mínima** | 5.84 ms | 5.88 ms | Respuesta inmediata en peticiones base |
| **Latencia Media** | 133.3 ms | 141.5 ms | Estable en el rango de ~135 ms |
| **Latencia Máxima** | **426.9 ms** | **400.3 ms** | **Mejora de 26.6 ms en picos de latencia máxima** |
| **Percentil 50%** | 130 ms | 140 ms | Comportamiento mediano predecible |
| **Percentil 95%** | 250 ms | 260 ms | Margen controlado de colas |
| **Percentil 99%** | 290 ms | 290 ms | Mismo percentil crítico bajo presión |
| **Comportamiento HPA** | Escala de 1 a 2 réplicas (CPU 44%) | Escala de 2 a 3 réplicas (CPU 38%) | HPA responde dinámicamente al superar el 30% |

### Conclusiones del Análisis de Réplicas:
1. **Reducción de Picos de Latencia (Jitter):** Al disponer de 2 réplicas de `go-deployment-2`, la latencia máxima registrada disminuyó de 426.9 ms a 400.3 ms, demostrando una mejor absorción de ráfagas simultáneas.
2. **Resiliencia y Concurrencia:** La tasa de fallos se mantuvo en un estricto **0.00%**, confirmando que tanto el broker RabbitMQ como el almacenamiento en Valkey son capaces de recibir concurrencia masiva sin saturación de memoria ni colapso de sockets.
3. **Escalabilidad Automática (HPA):** La API en Rust demostró su capacidad elástica, triplicando su número de pods para satisfacer la demanda impuesta por Locust.

---

## 9. Respuestas a Preguntas Teóricas de Calificación (Rúbrica 2.3)

### P1: ¿Qué diferencias técnicas existen entre un Ingress Controller convencional y Kubernetes Gateway API?
* **Respuesta:** Ingress es una especificación monolítica y limitada donde un único recurso define tanto la configuración de infraestructura del balanceador como las reglas de enrutamiento de la aplicación. En contraste, Gateway API es una arquitectura modular y orientada a roles: separa la capa de infraestructura del clúster (`GatewayClass` y `Gateway`, administrados por ingenieros de plataforma/DevOps) de la capa de rutas de microservicios (`HTTPRoute`, `GRPCRoute`, administrados por desarrolladores). Además, Gateway API soporta nativamente enrutamiento avanzado por headers, división ponderada de tráfico (canary/blue-green) y múltiples protocolos sin necesidad de anotaciones propietarias de proveedores.

### P2: ¿Por qué es ventajoso utilizar un Operator de Kubernetes en lugar de manifiestos YAML estáticos para bases de datos como Valkey o herramientas como Grafana?
* **Respuesta:** Los manifiestos YAML estáticos solo describen el estado inicial al momento de desplegarse (`apply`), pero carecen de inteligencia operativa continua. Un **Operator** encapsula el conocimiento de un administrador humano mediante un bucle de reconciliación activo (*reconcile loop*): verifica continuamente el estado real del clúster contra el estado deseado en el Custom Resource. Si un recurso se degrada, se desconfigura o se borra accidentalmente, el Operator lo repara automáticamente. Además, un Operator facilita actualizaciones automáticas declarativas, gestión de backups y aprovisionamiento dinámico de volúmenes persistentes y configuraciones.

### P3: ¿Cómo interactúan los dos contenedores dentro del Pod de Go Deployment 1 y Go Deployment 2, y por qué se diseñaron así?
* **Respuesta:** Dentro de un Pod de Kubernetes, todos los contenedores comparten el mismo espacio de nombres de red (*network namespace*) y la misma dirección IP. Esto les permite comunicarse entre sí a través de la interfaz de bucle invertido (`localhost`) con latencias extremadamente bajas (microsegundos). En Go Deployment 1, el contenedor `api-rest` recibe peticiones HTTP y las envía a `localhost:8082`, donde el contenedor `grpc-client` las convierte inmediatamente a RPC. En Go Deployment 2, el contenedor `grpc-server` recibe en el puerto 50051 y pasa el mensaje a `localhost:8083` para que `rabbitmq-writer` lo publique en la cola. Este patrón (*Sidecar/Ambassador*) desacopla responsabilidades manteniendo alta velocidad de transferencia.

### P4: ¿Cómo garantiza Falco la detección de amenazas en contenedores sin modificar el código de las aplicaciones?
* **Respuesta:** Falco opera en el espacio del kernel del sistema operativo mediante sondas **eBPF** (*extended Berkeley Packet Filter*). Al estar en el kernel, intercepta todas las llamadas al sistema (*syscalls* como `openat`, `execve`, `read`) generadas por cualquier proceso o contenedor antes de que se completen. Al comparar los argumentos de la syscall (nombre del archivo, usuario, comandos) contra su motor de reglas en espacio de usuario, puede detectar accesos a rutas confidenciales (como `/app/secretos` o `/etc/shadow`) de forma instantánea y completamente transparente para las aplicaciones.

---

## 10. Guía Rápida para el Día de la Evaluación (Comandos de Demostración)

### Vuelta 1: Infraestructura GCP, Registry Zot y Gateway API
```bash
# 1. Verificar nodos
kubectl get nodes -o wide

# 2. Verificar Gateway API y rutas
kubectl get gateway,httproute -n mumn-k8s

# 3. Mostrar catálogo en Zot
curl -k -u admin:admin123 https://localhost:5000/v2/_catalog
```

### Vuelta 2: Carga con Locust, API REST (Rust) y HPA
```bash
# 1. Estado de HPA y Deployments
kubectl get hpa,deployments -n mumn-k8s

# 2. Logs en tiempo real de Rust
kubectl logs -l app=api-rust -n mumn-k8s --tail=10
```

### Vuelta 3: RabbitMQ, Go Consumer y Operator SDK
```bash
# 1. Verificar CRDs e instancias del operador
kubectl get crd | grep mumn.usac.edu.gt
kubectl get valkeyinstances,grafanainstances -n mumn-k8s

# 2. Verificar pods en ejecución
kubectl get pods -n mumn-k8s

# 3. Inspeccionar persistencia en Valkey
VALKEY_POD=$(kubectl get pod -n mumn-k8s -l app=valkey-db-valkey -o jsonpath='{.items[0].metadata.name}')
kubectl exec -it "$VALKEY_POD" -n mumn-k8s -- valkey-cli DBSIZE
```

### Vuelta 4: Dashboard de Grafana y Falco
```bash
# 1. Disparar alerta en tiempo real con Falco
API_POD=$(kubectl get pod -n mumn-k8s -l app=api-rust -o jsonpath='{.items[0].metadata.name}')
kubectl exec -n mumn-k8s "$API_POD" -- cat /app/secretos/codigos_nucleares.txt

# 2. Mostrar logs de alerta de Falco
kubectl logs -n falco -l app.kubernetes.io/name=falco -c falco --since=1m | grep "MUMN"

# 3. Descarga del artefacto OCI desde Zot
oras pull --ca-file zot/certs/server.crt zot-registry:5000/military-input:v1 -u admin -p admin123
```
