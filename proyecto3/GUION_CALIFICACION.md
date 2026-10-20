# Guión Paso a Paso para el Día de la Calificación Presencial (M.U.M.N.K8s)

**Curso:** Sistemas Operativos 1  
**Estudiante:** Carlos Alfonzo Jared González Sagastume  
**Carnet:** `202500177`  
**País Asignado:** `ESP` (España) — *Asignado por terminación 7 según enunciado pág. 12*  
**Ruta Principal:** `/grpc-202500177`  
**Modalidad:** Local con Kind + Zot en Docker + Envoy Gateway (Autorizado por Auxiliares)  

---

> [!IMPORTANT]
> **REGLA DE ORO DE LA GUÍA OFICIAL:**
> *"Todo el sistema debe estar completamente desplegado y funcionando ANTES de iniciar el bloque de su grupo. No se permite compilar, desplegar o levantar servicios durante el turno."*
> Sigue este guión 15 minutos antes de tu turno para tener todo encendido y listo.

---

## PARTE 1: Cómo Encender Todo desde Cero (15 Minutos Antes)

Cuando prendas tu computadora en el laboratorio de la universidad, abre una terminal y sigue estos sencillos pasos:

### Paso 1.1: Verificar que Docker y los Contenedores Base Estén Activos
```bash
# 1. Asegurar permisos de docker
newgrp docker

# 2. Ver los contenedores de Kind y Zot
docker ps
```
*Si tu computadora se apagó o reinició y los contenedores de Kind están detenidos, inícialos con:*
```bash
docker start zot-registry mumn-k8s-control-plane mumn-k8s-worker mumn-k8s-worker2
```

### Paso 1.2: Verificar el Estado de Kubernetes
```bash
# Verificar que los 3 nodos estén en Ready
kubectl get nodes -o wide

# Verificar que todos los pods estén en Running
kubectl get pods -n mumn-k8s
```
*(Si algún pod de Go o Rust dice `Error` o `CrashLoop` tras reiniciar la laptop, reinícialo rápido con: `kubectl rollout restart deployment -n mumn-k8s`).*

### Paso 1.3: Asignar la IP al Gateway API (Garantizar Programmed: True)
Para que el Gateway API responda de inmediato:
```bash
kubectl patch svc -n envoy-gateway-system \
  $(kubectl get svc -n envoy-gateway-system -l gateway.envoyproxy.io/owning-gateway-name=mumn-gateway -o jsonpath='{.items[0].metadata.name}') \
  --subresource=status --type='merge' -p '{"status":{"loadBalancer":{"ingress":[{"ip":"172.19.0.2"}]}}}'
```
*Comprueba con:* `kubectl get gateway,httproute -n mumn-k8s` *(Debe decir `PROGRAMMED: True`).*

### Paso 1.4: Abrir los Servicios para el Navegador (2 Terminales)

* **Terminal A (Para Grafana):**
  ```bash
  kubectl port-forward -n mumn-k8s svc/grafana-server-svc 3000:3000
  ```
  *(Deja esta terminal abierta y minimizada).*

* **Terminal B (Para la Interfaz Web de Locust):**
  ```bash
  cd ~/USAC/SO1/202500177_LAB_SO1_2S2026/proyecto3
  source venv-locust/bin/activate
  locust -f locustfile.py --host=http://localhost:8080
  ```
  *(Deja esta terminal abierta y minimizada).*

---

## PARTE 2: Preparación de Pantallas Previas (Antes de que se Acerque el Auxiliar)

Antes del ingreso de tu turno, debes tener preparadas en tu pantalla exactamente estas pestañas:

1. **Pestaña de Terminal Principal:**
   - Ubicada en: `~/USAC/SO1/202500177_LAB_SO1_2S2026/proyecto3`.
   - Limpia (`clear`), lista para que el evaluador te pida comandos.

2. **Pestaña de Navegador 1 (Locust):**
   - URL: `http://localhost:8089`
   - Parámetros listos para dar clic:
     - **Number of users:** `20`
     - **Spawn rate:** `5`
     - **Host:** `http://localhost:8080`

3. **Pestaña de Navegador 2 (Zot Registry):**
   - URL: `https://localhost:5000/v2/_catalog`
   - Si pide credenciales: Usuario `admin`, Contraseña `admin123`.
   - Se verán todos los repositorios: `api-rust`, `go-consumer`, `go-dep1`, `go-dep2`, `grafana`, `military-input`, `mumn-operator`, `rabbitmq`, `valkey`.

4. **Pestaña de Navegador 3 (Grafana Dashboard):**
   - URL: `http://localhost:3000/d/mumn-k8s`
   - Inicia sesión con `admin` / `admin123`.
   - Pon el auto-refresh arriba a la derecha en **`5s`** y el rango de tiempo en **`Last 15 minutes`**.

---

## PARTE 3: Guión de Calificación en Vivo (Las 4 Vueltas)

Cuando el auxiliar pase a tu lugar para calificar, sigue este guión vuelta por vuelta:

---

### 🔹 VUELTA 1: Infraestructura GCP / Kind, Registry Zot y Gateway API (5 min)

> **Qué busca el auxiliar:** Verificar el clúster activo, que no uses Ingress tradicional sino Gateway API con tu carnet, y que las imágenes provengan de Zot.

#### 1. Ejecutar en tu terminal:
```bash
# 1. Verificar clúster y nodos activos
kubectl get nodes -o wide
```
* **Lo que muestra la pantalla:** 3 nodos (`mumn-k8s-control-plane`, `mumn-k8s-worker`, `mumn-k8s-worker2`) en estado `Ready` versión `v1.32.2`.
* **Lo que dices:** *"Ingeniero, aquí están los 3 nodos del clúster completamente operativos configurados en Linux"*.

#### 2. Ejecutar en tu terminal:
```bash
# 2. Verificar configuración del Gateway y las rutas
kubectl get gateway,httproute -n mumn-k8s
```
* **Lo que muestra la pantalla:**
  - `gateway.gateway.networking.k8s.io/mumn-gateway` con `CLASS: eg` y `PROGRAMMED: True`.
  - `httproute.gateway.networking.k8s.io/mumn-http-route` con la regla asociada.
* **Lo que dices:** *"Utilizamos Kubernetes Gateway API con Envoy Gateway en sustitución de Ingress convencional para evitar penalizaciones. La ruta expuesta es `/grpc-202500177` con mi número de carnet"*.

#### 3. Mostrar Pestaña de Navegador 2 (Zot Registry):
* Muestra la pantalla `https://localhost:5000/v2/_catalog`.
* **Demostrar el Artefacto OCI:** Ejecuta en la terminal para demostrar que Zot también almacena artefactos OCI:
  ```bash
  oras pull --ca-file zot/certs/server.crt zot-registry:5000/military-input:v1 -u admin -p admin123 -o /tmp/oci-eval
  cat /tmp/oci-eval/military-traffic-input.json
  ```
* **Lo que dices:** *"Todas las imágenes y el artefacto OCI de datos de entrada se alojan y descargan de forma segura desde Zot con HTTPS y autenticación"*.

---

### 🔹 VUELTA 2: Carga con Locust, API REST (Rust), gRPC y HPA (5 min)

> **Qué busca el auxiliar:** Ver el flujo activo enviando datos, la API Rust escalando con HPA (>30% CPU) y los logs en tiempo real.

#### 1. Mostrar Pestaña de Navegador 1 (Locust):
* Haz clic en el botón azul **`Start swarming`**.
* Muestra la tabla de **Statistics**: Verás las peticiones a `/grpc-202500177` subiendo a ~60-100 req/s con **0 fallos (0.00%)**.

#### 2. Ejecutar en tu terminal:
```bash
# 1. Estado del HPA y Pods de la API Rust
kubectl get hpa,deployments -n mumn-k8s
```
* **Lo que muestra la pantalla:** `api-rust-hpa` midiendo el uso de CPU (ej. `38%/30%`) y escalando el deployment `api-rust` de 1 a 2 y hasta 3 réplicas.
* **Lo que dices:** *"El HPA está configurado con Metrics Server para monitorear el consumo de CPU de la API en Rust. Al superar el umbral del 30%, escala automáticamente hasta 3 réplicas"*.

#### 3. Ejecutar en tu terminal:
```bash
# 2. Logs en tiempo real del flujo gRPC
kubectl logs -l app=api-rust -n mumn-k8s --tail=10
```
* **Lo que muestra la pantalla:**
  ```text
  [API-RUST -> FLUJO gRPC] Reporte recibido: País=ESP | Aviones=42 | Barcos=19 | Fecha=2026-10-20...
  ```
* **Demostrar la arquitectura de pods dobles:** Si te piden ver los servicios en Go:
  ```bash
  # Go Deployment 1 (2 contenedores: api-rest y grpc-client)
  kubectl logs -l app=go-deployment-1 -c grpc-client -n mumn-k8s --tail=5

  # Go Deployment 2 (2 contenedores: grpc-server y rabbitmq-writer)
  kubectl logs -l app=go-deployment-2 -c rabbitmq-writer -n mumn-k8s --tail=5
  ```
* **Lo que dices:** *"Cumpliendo con la resolución del auxiliar en el foro, los Deployments de Go tienen 2 contenedores por Pod comunicándose por localhost"* .

---

### 🔹 VUELTA 3: Broker RabbitMQ, Consumer y Operator SDK (Helm-based) (5 min)

> **Qué busca el auxiliar:** Verificar que Valkey y Grafana fueron creados como Custom Resources por tu propio Operator de Kubernetes, y que los datos se persisten en Valkey.

#### 1. Ejecutar en tu terminal:
```bash
# 1. Verificar Custom Resource Definitions (CRDs) e instancias creadas
kubectl get crd | grep mumn.usac.edu.gt
kubectl get valkeyinstances,grafanainstances -n mumn-k8s
```
* **Lo que muestra la pantalla:**
  - `grafanainstances.mumn.usac.edu.gt`
  - `valkeyinstances.mumn.usac.edu.gt`
  - Instancias: `valkey-db` y `grafana-dashboard`.
* **Lo que dices:** *"Construí un Operator de Kubernetes utilizando Operator SDK con el plugin de Helm. El Operator encapsula los Helm charts y reconcilia declarativamente tanto Valkey como Grafana"*.

#### 2. Ejecutar en tu terminal:
```bash
# 2. Verificar pods de RabbitMQ y Consumer Go
kubectl get pods -n mumn-k8s
```
* **Lo que muestra la pantalla:** Todos los pods en estado `Running`: `rabbitmq`, `go-consumer`, `valkey-db-valkey`, `grafana-server`.

#### 3. Ejecutar en tu terminal:
```bash
# 3. Inspeccionar persistencia en Valkey
VALKEY_POD=$(kubectl get pod -n mumn-k8s -l app=valkey-db-valkey -o jsonpath='{.items[0].metadata.name}')
kubectl exec -it "$VALKEY_POD" -n mumn-k8s -- valkey-cli DBSIZE
```
* **Lo que muestra la pantalla:** Un número mayor a 10 (las llaves activas en base de datos).
* **Si te pide ver las llaves guardadas:**
  ```bash
  kubectl exec -it "$VALKEY_POD" -n mumn-k8s -- valkey-cli KEYS "*"
  ```
* **Lo que dices:** *"Valkey cuenta con un PersistentVolumeClaim (PVC) de 1Gi gestionado por el Operador, garantizando persistencia de datos"*.

---

### 🔹 VUELTA 4: Dashboard en Grafana y Alertas de Falco (8 min)

> **Qué busca el auxiliar:** Comprobar visualmente las métricas en Grafana, tu país asignado (ESP), la serie temporal, la detección de intrusiones con Falco y el Manual Técnico.

#### 1. Mostrar Pestaña de Navegador 3 (Grafana Dashboard):
Muéstrale cada sección del dashboard:
* **Fila 1 (Tarjetas Numéricas):**
  - `Max. Aviones en Aire` y `Min. Aviones en Aire` (Azul).
  - `Max. Barcos en Mar` y `Min. Barcos en Mar` (Verde).
* **Fila 2:**
  - `Moda de Aviones en Aire` y `Moda de Barcos en Mar` (Tarjetas con números limpios).
  - `Top 5 Países: Aviones en Aire` y `Top 5 Países: Barcos en Mar` (Barras horizontales con puntaje).
* **Fila 3 (Tu Asignación Oficial de Carnet):**
  - **Tarjeta Izquierda:** `PAÍS: ESP (#202500177) - Total Reportes` (con el total acumulado en rojo/naranja).
  - **Gráfica de Líneas Derecha:** `Evolución Temporal del Tráfico - ESP (España)` (curvas de Aviones y Barcos evolucionando en el tiempo).
* **Fila 4:** Gráficas de pastel (*Pie Charts*) con la distribución de los 5 países (`ESP`, `USA`, `RUS`, `CHN`, `GTM`).

#### 2. Demostración de Seguridad en Tiempo Real con Falco (15 Puntos):
Dile al auxiliar: *"Ahora demostraré la regla personalizada de Falco para detectar accesos no autorizados a archivos confidenciales"*.

Ejecuta en la terminal:
```bash
# 1. Simular la intrusión leyendo el archivo protegido
API_POD=$(kubectl get pod -n mumn-k8s -l app=api-rust -o jsonpath='{.items[0].metadata.name}')
kubectl exec -n mumn-k8s "$API_POD" -- cat /app/secretos/codigos_nucleares.txt

# 2. Ver la alerta interceptada en los logs de Falco
kubectl logs -n falco -l app.kubernetes.io/name=falco -c falco --since=1m | grep "MUMN" | tail -n 1
```
* **Lo que muestra la pantalla:**
  ```text
  Warning MUMN sensitive file read (user=root uid=0 command=cat /app/secretos/codigos_nucleares.txt file=/app/secretos/codigos_nucleares.txt container=api-rust) rule=MUMN Sensitive Nuclear Codes Read
  ```
* **Lo que dices:** *"Falco opera mediante eBPF en el kernel de Linux. Al ejecutar `cat` en el archivo sensible, interceptó la syscall `openat` y emitió la alerta de seguridad en tiempo real con severidad Warning"*.

#### 3. Mostrar el Manual Técnico en GitHub:
Abre tu repositorio en GitHub y muestra que el archivo `MANUAL_TECNICO.md` y `README.md` están en la carpeta `proyecto3`, y que añadiste como colaboradores a `@JoseLorenzana272` y `@KINGR0X`.

---

## PARTE 4: Respuestas Rápidas para la Entrevista (10 Puntos)

Ten estas respuestas claras en la mente por si te preguntan:

1. **¿Por qué usamos Gateway API y no Ingress?**
   * *Respuesta:* Gateway API es el estándar moderno de Kubernetes. Desacopla la infraestructura del enrutamiento de microservicios (`GatewayClass` + `Gateway` vs `HTTPRoute`) y soporta nativamente múltiples protocolos sin requerir anotaciones propietarias.
2. **¿Cómo funciona el Operator de Kubernetes?**
   * *Respuesta:* Extiende la API mediante CRDs (`ValkeyInstance` y `GrafanaInstance`). Tiene un bucle de reconciliación activo (*reconcile loop*) que vigila que el Deployment, Service y PVC coincidan siempre con la plantilla declarada en el Helm chart.
3. **¿Cómo se comunican los 2 contenedores de Go?**
   * *Respuesta:* Comparten el mismo network namespace dentro del Pod, comunicándose directamente por `localhost` con latencias de microsegundos mediante el patrón Sidecar/Ambassador.
4. **¿Cómo escala el HPA?**
   * *Respuesta:* El HPA consulta a `metrics-server` cada 15 segundos el promedio de CPU de los pods de Rust frente al target del 30%. Al recibir carga de Locust, calcula `ceil(currentReplicas * (currentUsage / targetUsage))` y aumenta las réplicas hasta 3.

---

## PARTE 5: Cómo Apagar Todo de Forma Segura Ahora Mismo

Para dejar tu máquina limpia y fría, ejecuta esto:

```bash
# 1. Detener procesos locales de port-forward y Locust
pkill -f "kubectl port-forward" 2>/dev/null || true
pkill -f "locust" 2>/dev/null || true

# 2. Detener los contenedores de Kind y Zot (sin borrar datos)
docker stop zot-registry mumn-k8s-control-plane mumn-k8s-worker mumn-k8s-worker2
```

*(Cuando vuelvas a prender tu computadora, tus datos en Valkey, tus imágenes en Zot y todo tu clúster estarán intactos; solo ejecutas la **Parte 1** de este guión).*
