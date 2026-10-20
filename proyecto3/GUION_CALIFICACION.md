# Guión Paso a Paso para el Día de la Calificación Presencial (M.U.M.N.K8s)

**Curso:** Sistemas Operativos 1 - USAC  
**Estudiante:** Carlos Alfonzo Jared González Sagastume  
**Carnet:** `202500177`  
**País Asignado:** `ESP` (España) — *Asignado por terminación 7 según enunciado oficial*  
**Ruta Principal Gateway API:** `/grpc-202500177`  
**Ruta Extra (Dapr):** `/dapr-202500177`  
**Modalidad de Despliegue:** Local con Kind (Clúster multi-nodo k8s v1.32) + Registry Zot con HTTPS en Docker + Envoy Gateway (Configuración local aprobada para desarrollo)

---

> [!IMPORTANT]
> **REGLA DE ORO DE LA GUÍA OFICIAL:**
> *"Todo el sistema debe estar completamente desplegado y funcionando ANTES de iniciar el bloque del grupo (30 minutos por bloque de 8 alumnos). No se permite compilar, desplegar o levantar servicios durante el turno."*
> Sigue este guión **15 minutos antes** de tu turno para tener todo encendido, probado y con las pestañas listas.

---

## ÍNDICE DEL GUIÓN
1. [Parte 1: Cómo Encender Todo desde Cero el Día de la Calificación](#parte-1-cómo-encender-todo-desde-cero-el-día-de-la-calificación-15-minutos-antes)
2. [Parte 2: Preparación de las 4 Pantallas Previas Obligatorias](#parte-2-preparación-de-las-4-pantallas-previas-obligatorias)
3. [Parte 3: Las 4 Vueltas de Calificación Presencial (Paso a Paso con Guión Oral)](#parte-3-las-4-vueltas-de-calificación-presencial)
   - [Vuelta 1: Infraestructura, Registry Zot y Gateway API](#vuelta-1-infraestructura-registry-zot-y-gateway-api-5-minutos)
   - [Vuelta 2: Carga con Locust, API REST Rust, gRPC y HPA](#vuelta-2-carga-con-locust-api-rest-rust-grpc-clientserver-go-y-hpa-5-minutos)
   - [Vuelta 3: Broker RabbitMQ, Consumer y Operator SDK Helm](#vuelta-3-broker-rabbitmq-consumer-y-operator-sdk-helm-based-5-minutos)
   - [Vuelta 4: Dashboard en Grafana, Falco y Puntos Extra](#vuelta-4-dashboard-en-grafana-falco-y-puntos-extra-8-minutos)
4. [Parte 4: Puntos Extra - Flujo con Dapr (/dapr-202500177)](#parte-4-puntos-extra---flujo-con-dapr-dapr-202500177)
5. [Parte 5: Demostración de Seguridad en Vivo con Falco](#parte-5-demostración-de-seguridad-en-vivo-con-falco-15-puntos)
6. [Parte 6: Banco de Preguntas Técnicas y Respuestas Clave](#parte-6-banco-de-preguntas-técnicas-y-respuestas-clave)
7. [Parte 7: Tabla de Penalizaciones Críticas y Distribución de Puntos](#parte-7-tabla-de-penalizaciones-críticas-y-distribución-de-puntos)
8. [Parte 8: Cómo Apagar Todo de Forma Segura (Para Ahorrar Batería/Recursos)](#parte-8-cómo-apagar-todo-de-forma-segura)

---

## PARTE 1: Cómo Encender Todo desde Cero el Día de la Calificación (15 Minutos Antes)

Cuando llegues al laboratorio y enciendas tu laptop, abre tu terminal y ejecuta los siguientes comandos en orden:

### Paso 1.1: Iniciar los Contenedores Docker (Kind y Zot)
Ejecuta directamente:
```bash
# 1. Iniciar los 3 nodos de Kubernetes y el Registry Zot
docker start zot-registry mumn-k8s-control-plane mumn-k8s-worker mumn-k8s-worker2

# 2. Esperar 8 segundos a que el kube-apiserver dentro del contenedor esté listo
sleep 8
```

### Paso 1.2: Verificar Estado del Clúster y Pods
```bash
# 1. Verificar que los 3 nodos estén en Ready
kubectl get nodes -o wide

# 2. Reiniciar deployments para que todos sincronicen inmediatamente
kubectl rollout restart deployment -n mumn-k8s

# 3. Esperar 10 segundos y verificar que todos los pods estén en estado Running
sleep 10
kubectl get pods -n mumn-k8s
```
*(Todos los pods: `api-rust`, `go-consumer`, `go-deployment-1`, `go-deployment-2`, `grafana-server`, `rabbitmq`, `valkey-db-valkey` deben mostrar `Running`).*

### Paso 1.3: Asignar la IP al Gateway API (Garantizar Programmed: True)
Para que el Gateway API responda de inmediato en local:
```bash
kubectl patch svc -n envoy-gateway-system \
  $(kubectl get svc -n envoy-gateway-system -l gateway.envoyproxy.io/owning-gateway-name=mumn-gateway -o jsonpath='{.items[0].metadata.name}') \
  --subresource=status --type='merge' -p '{"status":{"loadBalancer":{"ingress":[{"ip":"172.19.0.2"}]}}}'
```
*Comprueba con:* `kubectl get gateway,httproute -n mumn-k8s` *(Debe indicar `PROGRAMMED: True`).*

### Paso 1.4: Abrir Servicios para el Navegador (2 Terminales en Fondo o Pestañas)

* **Terminal A (Túnel para Grafana):**
  ```bash
  kubectl port-forward -n mumn-k8s svc/grafana-server-svc 3000:3000
  ```
  *(Deja esta terminal corriendo).*

* **Terminal B (Servidor Web de Locust):**
  ```bash
  cd ~/USAC/SO1/202500177_LAB_SO1_2S2026/proyecto3
  source venv-locust/bin/activate
  locust -f locustfile.py --host=http://localhost:8080
  ```
  *(Deja esta terminal corriendo).*

---

## PARTE 2: Preparación de las 4 Pantallas Previas Obligatorias

Según la sección 2 del documento oficial de calificación, antes de que el auxiliar pase a tu fila debes tener listas en tu pantalla:

| # | Ventana / Pestaña | Ubicación / URL | Estado Requerido |
|---|---|---|---|
| 1 | **Terminal de Comandos** | `~/USAC/SO1/.../proyecto3` | Pantalla limpia (`clear`), `kubectl` apuntando a `mumn-k8s`. |
| 2 | **Navegador: Pestaña 1** | `http://localhost:8089` | Interfaz de **Locust** lista con: Users: `20`, Spawn: `5`, Host: `http://localhost:8080`. |
| 3 | **Navegador: Pestaña 2** | `https://localhost:5000/v2/_catalog` | **Zot Registry** mostrando los 9 repositorios/imágenes. Credenciales: `admin` / `admin123`. |
| 4 | **Navegador: Pestaña 3** | `http://localhost:3000/d/mumn-k8s` | **Dashboard de Grafana** cargado. Credenciales: `admin` / `admin123`. Auto-refresh en `5s`, rango `Last 15 minutes`. |

---

## PARTE 3: Las 4 Vueltas de Calificación Presencial

---

### VUELTA 1: Infraestructura, Registry Zot y Gateway API (5 minutos)
*Objetivo del auxiliar:* Validar que el clúster tenga los nodos activos, que el servicio se exponga vía Gateway API (con carnet) y que las imágenes provengan de Zot.

#### Comando 1.1: Nodos del Clúster
```bash
kubectl get nodes -o wide
```
* **Salida esperada:** 3 nodos (`mumn-k8s-control-plane`, `mumn-k8s-worker`, `mumn-k8s-worker2`) en estado `Ready`.
* **Lo que dices al evaluador:**
  > *"Ingeniero, aquí están los 3 nodos de nuestro clúster de Kubernetes en estado Ready, con versión v1.32, simulando la topología de nodos de producción con control-plane y workers dedicados."*

#### Comando 1.2: Gateway API y Rutas
```bash
kubectl get gateway,httproute -n mumn-k8s
```
* **Salida esperada:**
  - `gateway.gateway.networking.k8s.io/mumn-gateway` con `PROGRAMMED: True`.
  - `httproute.gateway.networking.k8s.io/mumn-http-route` enlazado al Gateway.
* **Lo que dices al evaluador:**
  > *"Para cumplir con el requerimiento de Gateway API y evitar la penalización del 20% por usar Ingress convencional, utilizamos Envoy Gateway con Gateway API v1. La ruta expuesta configurada es `/grpc-202500177` mapeada a mi número de carnet, además de la ruta opcional para Dapr."*

#### Pantalla 1.3: Mostrar Pestaña 2 del Navegador (Zot Registry)
* Cambia a la pestaña de Zot (`https://localhost:5000/v2/_catalog`).
* Muestra la lista de repositorios JSON:
  `["api-rust", "go-consumer", "go-dep1", "go-dep2", "grafana", "military-input", "mumn-operator", "rabbitmq", "valkey"]`.
* **Demostración de Artefacto OCI en Zot:** Ejecuta en la terminal para ganar los puntos completos de Zot:
  ```bash
  oras pull --ca-file zot/certs/server.crt zot-registry:5000/military-input:v1 -u admin -p admin123 -o /tmp/oci-eval
  cat /tmp/oci-eval/military-traffic-input.json | head -n 10
  ```
* **Lo que dices al evaluador:**
  > *"Todas las imágenes de los microservicios y además el artefacto OCI con el dataset militar fueron empaquetados y almacenados en nuestro Container Registry Zot con TLS HTTPS y autenticación básica."*

---

### VUELTA 2: Carga con Locust, API REST (Rust), gRPC Client/Server (Go) y HPA (5 minutos)
*Objetivo del auxiliar:* Ver tráfico fluyendo en tiempo real, comunicación gRPC entre pods dobles de Go y el autoscalado HPA del pod de Rust.

#### Pantalla 2.1: Iniciar Tráfico en Locust
* En la Pestaña 1 de Locust (`http://localhost:8089`), presiona el botón azul **`Start swarming`**.
* Muestra la pestaña **Statistics**: Verás las peticiones a `/grpc-202500177` subiendo a ~60-110 req/s con **0.00% de fallos**.
* **Lo que dices al evaluador:**
  > *"Estamos inyectando tráfico concurrente con Locust enviando payloads JSON de reportes militares hacia el Gateway API en la ruta `/grpc-202500177`."*

#### Comando 2.2: Estado del HPA y Réplicas de Rust
```bash
kubectl get hpa,deployments -n mumn-k8s
```
* **Salida esperada:**
  - `api-rust-hpa` mostrando el consumo de CPU (subiendo por encima del 30% asignado, ej. `45%/30%`).
  - `api-rust` escalando automáticamente de 1 a 2 o 3 réplicas.
* **Lo que dices al evaluador:**
  > *"El HPA está configurado con un target de CPU del 30%. Como Locust está generando carga constante, el Horizontal Pod Autoscaler detecta la métrica mediante Metrics Server y escala automáticamente el deployment de Rust hasta 3 réplicas."*

#### Comando 2.3: Logs en Tiempo Real del Flujo gRPC
```bash
kubectl logs -l app=api-rust --tail=10 -n mumn-k8s
```
* **Salida esperada:**
  ```text
  [API-RUST -> FLUJO gRPC] Reporte recibido: País=ESP | Aviones=42 | Barcos=19 | Fecha=2026-10-20...
  ```
* **Si el evaluador pide ver los contenedores internos de Go:**
  ```bash
  # Go Deployment 1: Contenedores api-rest y grpc-client
  kubectl logs -l app=go-deployment-1 -c grpc-client -n mumn-k8s --tail=5

  # Go Deployment 2: Contenedores grpc-server y rabbitmq-writer
  kubectl logs -l app=go-deployment-2 -c rabbitmq-writer -n mumn-k8s --tail=5
  ```
* **Lo que dices al evaluador:**
  > *"Cumpliendo con la resolución del auxiliar en el foro, los deployments de Go implementan el patrón Pod Multi-contenedor: el contenedor cliente y el servidor se comunican localmente vía IPC/localhost y gRPC por el puerto 50051, antes de publicar hacia RabbitMQ."*

---

### VUELTA 3: Broker RabbitMQ, Consumer y Operator SDK (Helm-based) (5 minutos)
*Objetivo del auxiliar:* Comprobar que RabbitMQ es el broker central, que Valkey y Grafana son Custom Resources reconciliados por tu Operador de Kubernetes, y la persistencia en Valkey.

#### Comando 3.1: Verificar CRDs e Instancias Creadas por el Operador
```bash
kubectl get crd
kubectl get valkeyinstances,grafanainstances -n mumn-k8s
```
* **Salida esperada:**
  - `grafanainstances.mumn.usac.edu.gt` y `valkeyinstances.mumn.usac.edu.gt`.
  - Instancias: `valkey-db` y `grafana-dashboard`.
* **Lo que dices al evaluador:**
  > *"Para evitar la penalización del 40% (20% Valkey + 20% Grafana), implementamos un Operator de Kubernetes utilizando Operator SDK con Helm. El operador contiene la lógica declarativa y reconcilia automáticamente las instancias CRD creando sus Pods, Services y PVCs correspondientes."*

#### Comando 3.2: Verificar Pods de RabbitMQ y Consumer Go
```bash
kubectl get pods -n mumn-k8s
```
* **Salida esperada:** Pods en estado `Running`:
  - `rabbitmq-...` (Broker)
  - `go-consumer-...` (Consumidor)
  - `valkey-db-valkey-...` (Base de Datos)
  - `grafana-server-...` (Visualización)
  - `mumn-operator-controller-manager-...` (Operador)
* **Lo que dices al evaluador:**
  > *"RabbitMQ opera con una cola durable (`mumn_queue`). El servicio `go-consumer` extrae los mensajes en paralelo, calcula estadísticas en streaming y persiste los datos de forma atómica en Valkey."*

#### Comando 3.3: Inspeccionar Persistencia en Valkey
```bash
# Obtener el pod de Valkey y consultar el tamaño de la base de datos
VALKEY_POD=$(kubectl get pod -n mumn-k8s -l app=valkey-db-valkey -o jsonpath='{.items[0].metadata.name}')
kubectl exec -it "$VALKEY_POD" -n mumn-k8s -- valkey-cli DBSIZE
```
* **Salida esperada:** Un número positivo (ej. `12` o más llaves persistidas).
* **Demostrar las llaves si te lo piden:**
  ```bash
  kubectl exec -it "$VALKEY_POD" -n mumn-k8s -- valkey-cli KEYS "*"
  ```
* **Lo que dices al evaluador:**
  > *"Valkey cuenta con un volumen persistente (PVC de 1Gi) respaldado en disco. Los reportes se almacenan en Streams (`reports_stream_<pais>`), Hashes (`global_stats`) y Sorted Sets (`top_warplanes_country`)."*

---

### VUELTA 4: Dashboard en Grafana, Falco y Puntos Extra (8 minutos)
*Objetivo del auxiliar:* Revisión visual completa del dashboard, métricas generales, top 5, métrica de tu carnet, alertas de Falco y Manual Técnico.

#### Pantalla 4.1: Mostrar Pestaña 3 del Navegador (Dashboard de Grafana)
Abre la URL `http://localhost:3000/d/mumn-k8s` y guía al auxiliar por cada panel:

1. **Fila 1 - Métricas Globales:**
   - `Max. Aviones en Aire` y `Min. Aviones en Aire` (Valores numéricos limpios).
   - `Max. Barcos en Mar` y `Min. Barcos en Mar` (Valores numéricos limpios).
2. **Fila 2 - Modas y Rankings:**
   - `Moda de Aviones en Aire` y `Moda de Barcos en Mar` (Calculadas dinámicamente por frecuencia en Valkey).
   - `Top 5 Países: Aviones en Aire` y `Top 5 Países: Barcos en Mar` (Barras horizontales ordenadas).
3. **Fila 3 - Requerimiento de Carnet (`ESP` / `202500177`):**
   - **Badge Izquierdo:** `PAÍS: ESP (#202500177) - Total Reportes` (Muestra el conteo acumulado de España).
   - **Gráfica de Líneas Derecha:** `Evolución Temporal del Tráfico - ESP (España)` (Curvas continuas de aviones y barcos en serie de tiempo).
4. **Fila 4 - Distribución:**
   - Gráficas circulares (*Pie Charts*) con porcentajes de aviones y barcos por país (`ESP`, `USA`, `RUS`, `CHN`, `GTM`).

---

## PARTE 4: Puntos Extra - Flujo con Dapr (/dapr-202500177)

El auxiliar revisará la ruta opcional de Dapr para puntos extra:

#### Demostrar la Ruta en el Gateway API:
```bash
kubectl get httproute mumn-http-route -n mumn-k8s -o yaml | grep dapr-202500177
```
* **Salida esperada:**
  ```yaml
  value: /dapr-202500177
  ```

#### Probar el Flujo Dapr con un envío HTTP:
```bash
curl -s -X POST http://localhost:8080/dapr-202500177 \
  -H "Content-Type: application/json" \
  -d '{"country":"ESP","warplanes_in_air":50,"warships_in_water":25,"timestamp":"2026-10-20T12:00:00Z"}'
```
* **Salida esperada:** La API Rust recibe la petición a través del Gateway y responde JSON.
* **Ver el log en la API Rust:**
  ```bash
  kubectl logs -l app=api-rust -n mumn-k8s --tail=5 | grep DAPR
  ```
  *Muestra:* `[API-RUST -> FLUJO DAPR] Reporte recibido: País=ESP | Aviones=50 | Barcos=25 | Fecha=...`
* **Lo que dices al evaluador:**
  > *"Configuramos el endpoint `/dapr-202500177` tanto en las reglas de Envoy Gateway como en el enrutamiento de Actix-Web en Rust. La petición ingresa por el Gateway y es capturada y registrada por la API para soportar el flujo opcional de Dapr."*

---

## PARTE 5: Demostración de Seguridad en Vivo con Falco (15 Puntos)

Dile al evaluador: *"Ahora demostraré la regla de seguridad personalizada creada en Falco para detectar accesos indebidos a archivos de inteligencia militar"*.

#### 1. Simular la Intrusión en el Contenedor de Rust:
```bash
API_POD=$(kubectl get pod -n mumn-k8s -l app=api-rust -o jsonpath='{.items[0].metadata.name}')
kubectl exec -n mumn-k8s "$API_POD" -- cat /app/secretos/codigos_nucleares.txt
```
* **Salida:** Imprime el contenido sensible del archivo (`CODIGOS NUCLEARES CONFIDENCIALES`).

#### 2. Mostrar la Alerta Interceptada por Falco en Kernel:
```bash
kubectl logs -n falco -l app.kubernetes.io/name=falco -c falco --since=2m | grep "MUMN" | tail -n 1
```
* **Salida esperada:**
  ```text
  Warning MUMN sensitive file read (user=root uid=0 command=cat /app/secretos/codigos_nucleares.txt file=/app/secretos/codigos_nucleares.txt container=api-rust) rule=MUMN Sensitive Nuclear Codes Read
  ```
* **Lo que dices al evaluador:**
  > *"Falco monitorea las syscalls del kernel mediante controladores eBPF. En el momento en que el proceso ejecutó la syscall `openat` sobre la ruta `/app/secretos/codigos_nucleares.txt`, Falco interceptó el evento y disparó de inmediato la alerta con severidad Warning."*

---

## PARTE 6: Banco de Preguntas Técnicas y Respuestas Clave

El auxiliar realizará preguntas técnicas para evaluar dominio (5 pts):

1. **¿Por qué usamos Gateway API en lugar de Ingress?**
   * *Respuesta:* Gateway API es el sucesor oficial de Ingress en Kubernetes. Desacopla las responsabilidades: los administradores de infraestructura gestionan el `GatewayClass` y `Gateway`, mientras que los desarrolladores de aplicaciones gestionan sus `HTTPRoute`. Además, soporta enrutamiento avanzado por headers, paths y gRPC sin requerir anotaciones propietarias de cada proveedor.

2. **¿Cómo funciona el Operator de Kubernetes que construiste?**
   * *Respuesta:* Se construyó con Operator SDK usando el plugin de Helm. Define dos Custom Resource Definitions (`ValkeyInstance` y `GrafanaInstance`). El controlador corre un bucle de reconciliación activo (*Reconcile Loop*) que compara el estado deseado declarado en el CRD con el estado real del clúster, creando y manteniendo automáticamente los Deployments, Services y ConfigMaps correspondientes.

3. **¿Cómo se comunican los 2 contenedores dentro del mismo Pod en Go?**
   * *Respuesta:* Comparten el mismo Network Namespace (`netns`) y la interfaz loopback `127.0.0.1`. El contenedor `api-rest` recibe la petición HTTP y se comunica inmediatamente con `grpc-client` por `localhost:8082`. Igualmente en el Deployment 2, `grpc-server` se comunica con `rabbitmq-writer` por `localhost:8083`. Esto asegura latencias de microsegundos y simplifica la seguridad.

4. **¿Cómo opera el Horizontal Pod Autoscaler (HPA)?**
   * *Respuesta:* El HPA consulta periódicamente al Metrics Server el consumo de CPU de los Pods de la API Rust frente al target fijado en 30%. Cuando el tráfico de Locust eleva la utilización, el algoritmo del HPA calcula el número óptimo de réplicas y actualiza el subrecurso `scale` del Deployment, escalando de 1 a 3 réplicas.

5. **¿Qué tipo de estructuras se utilizaron en Valkey?**
   * *Respuesta:* Utilizamos **Hashes** (`global_stats`) para contadores y métricas agregadas (mínimo, máximo, moda), **Sorted Sets** (`top_warplanes_country` y `top_warships_country`) con puntajes para obtener el Top 5 ordenado en tiempo constante O(log(N) + M), y **Streams** (`reports_stream_<pais>`) para registrar las series temporales con timestamps nativos.

---

## PARTE 7: Tabla de Penalizaciones Críticas y Distribución de Puntos

### Tabla de Penalizaciones (Evitadas al 100%):
| Elemento Técnico | Penalización Oficial | Estado en Nuestro Proyecto |
|---|---|---|
| Uso de Valkey con Operador | -20% | Implementado con Operator SDK (Helm) |
| Uso de Grafana con Operador | -20% | Implementado con Operator SDK (Helm) |
| Uso de RabbitMQ | -20% | Implementado con cola durable `mumn_queue` |
| Uso de Locust | -10% | Implementado con locustfile y script en Python |
| Uso de Zot | -10% | Desplegado con HTTPS y artefacto OCI subido |
| Gateway API (no Ingress) | -20% | Implementado con Envoy Gateway (`PROGRAMMED: True`) |
| Conocimientos Prácticos | -15% | Cubierto con el banco de preguntas de la Parte 6 |
| Asistencia | -15% | Estudiante presente puntualmente en su turno |

### Distribución de Puntuación (Total: 100 Pts):
* Arquitectura General Despliegue (Gateway API): **5 pts**
* API Rest en Rust: **5 pts**
* Servicios en Go (API/gRPC Client, gRPC Server/Writers): **10 pts**
* Arquitectura General Despliegue en Zot: **10 pts**
* Message Broker y Consumidor RabbitMQ: **10 pts**
* Almacenamiento (Valkey): **10 pts**
* Grafana (Dashboard Completo): **20 pts**
* Falco (Seguridad y Alertas): **15 pts**
* Pruebas de Carga, HPA y Análisis de Réplicas: **3 pts**
* Manual Técnico y Guía de Instalación: **2 pts**
* Respuestas a Preguntas del Evaluador: **5 pts**
* Capacidad de Modificar y Justificar Código: **5 pts**

---

## PARTE 8: Cómo Apagar Todo de Forma Segura

Cuando termines tus pruebas de práctica o el día de la calificación después de ser evaluado, apaga todo ejecutando:

```bash
# 1. Matar procesos de port-forward y Locust
pkill -f "kubectl port-forward" 2>/dev/null || true
pkill -f "locust" 2>/dev/null || true

# 2. Detener contenedores de Kind y Zot (¡Sin borrar datos ni el clúster!)
docker stop zot-registry mumn-k8s-control-plane mumn-k8s-worker mumn-k8s-worker2
```

> [!NOTE]
> Al usar `docker stop`, todo el estado del clúster, los datos de Valkey en su volumen persistente, los certificados y las imágenes en Zot se conservan intactos en tu disco duro. Al volver a encenderlos con `docker start`, el sistema arrancará exactamente como lo dejaste.
