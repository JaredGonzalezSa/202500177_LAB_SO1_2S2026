# Guión de Calificación Presencial (M.U.M.N.K8s)

**Curso:** Sistemas Operativos 1 - USAC  
**Estudiante:** Carlos Alfonzo Jared González Sagastume  
**Carnet:** `202500177`  
**País Asignado:** `ESP` (España) — *Asignado por terminación 7 según enunciado oficial*  
**Ruta Gateway Principal:** `/grpc-202500177`  
**Ruta Gateway Extra (Dapr):** `/dapr-202500177`  
**Modalidad de Despliegue:** Local con Kind (Clúster multi-nodo k8s v1.32) + Registry Zot con HTTPS en Docker + Envoy Gateway

---

> [!IMPORTANT]
> **REGLAS DE LA EVALUACIÓN OFICIAL (NUEVA GUÍA):**
> 1. **Modalidad:** Evaluación presencial por bloques de 5 estudiantes.
> 2. **Regla de Oro:** *"Todo el sistema debe estar completamente desplegado y funcionando ANTES de iniciar el bloque del grupo. No se permite compilar, desplegar o levantar servicios durante el turno."*
> Sigue este guión **15 minutos antes** de tu turno para encender todo, verificar los pods y tener las 4 pantallas listas.

---

## ÍNDICE DEL GUIÓN
1. [FASE 0: Cómo Encender Todo desde Cero (Al Prender tu Laptop)](#fase-0-cómo-encender-todo-desde-cero-al-prender-tu-laptop)
2. [FASE 1: Preparación de las 4 Pantallas Previas Obligatorias](#fase-1-preparación-de-las-4-pantallas-previas-obligatorias)
3. [FASE 2: Ejecución de la Calificación (Orden Exacto de la Nueva Guía)](#fase-2-ejecución-de-la-calificación-orden-de-la-rúbrica)
   - [Parte 0: Entrega en UEDI y Classroom](#parte-0-entrega-en-uedi-y-classroom)
   - [Parte 1: Implementación Funcional](#parte-1-implementación-funcional)
     - [1.1 Arquitectura general, despliegue (Gateway API)](#11-arquitectura-general-despliegue-gateway-api)
     - [1.2 API REST en Rust y HPA](#12-api-rest-en-rust)
     - [1.3 Servicios en Go (API/gRPC Client, gRPC Server/Writers)](#13-servicios-en-go-apigrpc-client-grpc-serverwriters)
     - [1.4 Arquitectura general, despliegue en Zot](#14-arquitectura-general-despliegue-en-zot)
     - [1.5 Message broker y consumidor RabbitMQ](#15-message-broker-y-consumidor-rabbitmq)
     - [1.6 Almacenamiento (Valkey) y Operador](#16-almacenamiento-valkey)
     - [1.7 Grafana (Dashboard Completo del Operador)](#17-grafana)
     - [1.8 Falco (Detección de Intrusiones en Kernel)](#18-falco)
   - [Parte 2: Pruebas y Documentación](#parte-2-pruebas-y-documentación)
     - [2.1 Pruebas de carga, HPA y análisis de réplicas](#21-pruebas-de-carga-hpa-y-análisis-de-réplicas)
     - [2.2 Manual técnico y guía de instalación](#22-manual-técnico-y-guía-de-instalación)
     - [2.3 Respuestas a preguntas clave](#23-respuestas-a-preguntas)
     - [2.4 Capacidad de modificar y justificar código en revisión](#24-capacidad-de-modificar-y-justificar-código-en-revisión)
   - [Parte 4: Puntos Extra (Flujo con Dapr)](#parte-4-extra---puntos-extra-flujo-con-dapr)
4. [FASE 3: Cómo Apagar Todo de Forma Segura al Terminar](#fase-3-cómo-apagar-todo-de-forma-segura-al-terminar)

---

## FASE 0: Cómo Encender Todo desde Cero (Al Prender tu Laptop)

Cuando llegues a la universidad y enciendas tu laptop, abre tu terminal principal y corre estos 3 pasos:

### Paso 0.1: Iniciar Contenedores de Kubernetes y Zot
```bash
# Asegurar que el puerto 3000 esté libre deteniendo contenedores antiguos ajenos
docker stop grafana_dashboard 2>/dev/null || true

# Iniciar los nodos de Kind y el registry Zot
docker start zot-registry mumn-k8s-control-plane mumn-k8s-worker mumn-k8s-worker2

# Esperar 8 segundos a que el kube-apiserver termine de iniciar
sleep 8
```

### Paso 0.2: Verificar Nodos y Sincronizar Pods
```bash
# 1. Verificar que los 3 nodos estén en Ready
kubectl get nodes -o wide

# 2. Reiniciar deployments para sincronización limpia de conexiones
kubectl rollout restart deployment -n mumn-k8s

# 3. Esperar a que todos los pods terminen de sincronizarse y alcancen estado Ready
kubectl wait --for=condition=ready pod --all -n mumn-k8s --timeout=60s

# 4. Confirmar que todos los pods estén en Running
kubectl get pods -n mumn-k8s
```
*(Todos los pods: `api-rust`, `go-consumer`, `go-deployment-1`, `go-deployment-2`, `grafana-server`, `rabbitmq`, `valkey-db-valkey` mostrarán `Running` al 100%).*

### Paso 0.3: Asignar la IP al Gateway API
```bash
kubectl patch svc -n envoy-gateway-system \
  $(kubectl get svc -n envoy-gateway-system -l gateway.envoyproxy.io/owning-gateway-name=mumn-gateway -o jsonpath='{.items[0].metadata.name}') \
  --subresource=status --type='merge' -p '{"status":{"loadBalancer":{"ingress":[{"ip":"172.19.0.2"}]}}}'
```
*Comprueba con:* `kubectl get gateway,httproute -n mumn-k8s` *(Debe indicar `PROGRAMMED: True`).*

### Paso 0.4: Abrir Servicios para el Navegador (En 2 Terminales Nuevas)

* **Terminal A (Túnel para Grafana):**
  ```bash
  kubectl port-forward -n mumn-k8s svc/grafana-server-svc 3000:3000
  ```
  *(Deja esta terminal abierta minimizada).*

* **Terminal B (Servidor Web de Locust):**
  ```bash
  cd ~/USAC/SO1/202500177_LAB_SO1_2S2026/proyecto3
  source venv-locust/bin/activate
  locust -f locustfile.py --host=http://localhost:8080
  ```
  *(Deja esta terminal abierta minimizada).*

---

## FASE 1: Preparación de las 4 Pantallas Previas Obligatorias

Antes del ingreso de tu grupo de 5 estudiantes, debes tener listas en tu pantalla exactamente estas 4 ventanas/pestañas:

| # | Ventana / Pestaña | Ubicación / URL | Estado Requerido |
|---|---|---|---|
| 1 | **Pestaña de Terminal** | `~/USAC/SO1/.../proyecto3` | Pantalla limpia (`clear`), `kubectl` apuntando al clúster `mumn-k8s`. |
| 2 | **Pestaña de Navegador 1** | `http://localhost:8089` | **Locust** listo con parámetros: Users: `20`, Spawn rate: `5`, Host: `http://localhost:8080`. |
| 3 | **Pestaña de Navegador 2** | `https://localhost:5000/v2/_catalog` | **Zot Registry** mostrando los 9 repositorios/imágenes. Credenciales: `admin` / `admin123`. |
| 4 | **Pestaña de Navegador 3** | `http://localhost:3000/d/mumn-k8s` | **Grafana Dashboard** cargado con Auto-refresh en `5s` y rango `Last 15 minutes`. |

---

## FASE 2: Ejecución de la Calificación (Orden de la Rúbrica)

---

### Parte 0: Entrega en UEDI y Classroom
* **Verificación:** Muestra tu repositorio de GitHub abierto en el navegador.
* **Puntos clave a señalar:**
  - Repositorio privado con los colaboradores agregados: `@JoseLorenzana272` y `@KINGR0X`.
  - Estructura limpia con commits descriptivos.
  - Documentos técnicos `MANUAL_TECNICO.md` y `README.md` presentes en la carpeta `proyecto3`.

---

### Parte 1: Implementación Funcional

#### 1.1 Arquitectura general, despliegue (Gateway API)
> **Objetivo:** Demostrar el despliegue efectivo del clúster y la exposición de servicios mediante Kubernetes Gateway API con la ruta `/grpc-202500177`.

* **Comandos en tu terminal:**
  ```bash
  kubectl get nodes -o wide
  kubectl get gateway,httproute -n mumn-k8s
  ```
* **Salida esperada:**
  - 3 nodos (`mumn-k8s-control-plane`, `mumn-k8s-worker`, `mumn-k8s-worker2`) en estado `Ready` versión `v1.32.2`.
  - Gateway `mumn-gateway` con `CLASS: eg` y `PROGRAMMED: True`.
  - HTTPRoute `mumn-http-route` enlazado con la ruta `/grpc-202500177`.
* **Lo que dices al evaluador:**
  > *"Ingeniero, aquí están los 3 nodos del clúster completamente operativos. Para el enrutamiento utilizamos el estándar moderno Kubernetes Gateway API con Envoy Gateway en sustitución de Ingress tradicional, exponiendo el servicio en la ruta oficial `/grpc-202500177` correspondiente a mi carnet."*

---

#### 1.2 API REST en Rust
> **Objetivo:** Demostrar que la API en Rust funciona y escala automáticamente con el Horizontal Pod Autoscaler (HPA).

* **Paso A: Iniciar el tráfico en Locust:**
  - Ve a la **Pestaña de Navegador 1** (`http://localhost:8089`) y presiona el botón azul **`Start swarming`**.
  - Verás el envío de payloads JSON de reportes militares subiendo a ~65-110 req/s con 0.00% fallos.

* **Paso B: Ejecutar en tu terminal:**
  ```bash
  kubectl get hpa,deployments -n mumn-k8s
  ```
* **Salida esperada:**
  - `api-rust-hpa` midiendo el uso de CPU por encima del target (`42%/30%`).
  - El deployment `api-rust` escalando automáticamente de 1 a 2 y hasta 3 réplicas.
* **Lo que dices al evaluador:**
  > *"La API REST fue desarrollada en Rust utilizando Actix-Web para máxima eficiencia. El HPA monitorea el consumo de CPU mediante Metrics Server con un umbral del 30%; al recibir la carga concurrente de Locust, escala automáticamente el pod de Rust para garantizar la disponibilidad."*

---

#### 1.3 Servicios en Go (API/gRPC Client, gRPC Server/Writers)
> **Objetivo:** Verificar la comunicación entre servicios (Rust -> Go gRPC Client -> Go gRPC Server/Writer) y el manejo de concurrencia.

* **Comando oficial de la guía en tu terminal:**
  ```bash
  kubectl logs -l app=api-rust --tail=10 -n mumn-k8s
  ```
* **Salida esperada:**
  ```text
  [API-RUST -> FLUJO gRPC] Reporte recibido: País=ESP | Aviones=42 | Barcos=14 | Fecha=2026-10-22...
  [API-RUST -> FLUJO gRPC] Reporte recibido: País=USA | Aviones=38 | Barcos=20 | Fecha=2026-10-22...
  ```

* **Comandos complementarios para mostrar los Pods Multi-contenedor de Go:**
  ```bash
  # Go Deployment 1 (Contenedor cliente gRPC)
  kubectl logs -l app=go-deployment-1 -c grpc-client -n mumn-k8s --tail=5

  # Go Deployment 2 (Contenedor escritor RabbitMQ)
  kubectl logs -l app=go-deployment-2 -c rabbitmq-writer -n mumn-k8s --tail=5
  ```
* **Salida esperada:**
  - `[GO gRPC CLIENT] Preparando envío gRPC de país: ESP`
  - `[RABBITMQ WRITER] Mensaje publicado en cola 'mumn_queue': {"country":"esp", ...}`
* **Lo que dices al evaluador:**
  > *"Cumpliendo con la resolución oficial del foro, los Deployments de Go implementan el patrón Pod Multi-contenedor: la API REST en Rust reenvía a Go Deployment 1, donde el cliente gRPC se conecta al servidor gRPC de Go Deployment 2 a través de buffers concurrentes por el puerto 50051, publicando finalmente hacia RabbitMQ."*

---

#### 1.4 Arquitectura general, despliegue en Zot
> **Objetivo:** Validar que Zot esté desplegado fuera del clúster con HTTPS y almacene todas las imágenes Docker y artefactos.

* **Paso A: Mostrar la Pestaña de Navegador 2 (Zot Registry):**
  - Muestra la URL `https://localhost:5000/v2/_catalog`.
  - Muestra el catálogo de imágenes: `["api-rust", "go-consumer", "go-dep1", "go-dep2", "grafana", "military-input", "mumn-operator", "rabbitmq", "valkey"]`.

* **Paso B: Descarga en vivo del Artefacto OCI (military-input:v1):**
  ```bash
  oras pull --ca-file zot/certs/server.crt zot-registry:5000/military-input:v1 -u admin -p admin123 -o /tmp/oci-eval
  cat /tmp/oci-eval/military-traffic-input.json | head -n 10
  ```
* **Salida esperada:** Descarga 100% exitosa del archivo JSON con los reportes militares.
* **Lo que dices al evaluador:**
  > *"Zot está desplegado como un servicio independiente fuera del clúster, configurado con certificados TLS HTTPS y autenticación. Todas las imágenes de los microservicios y el artefacto OCI de datos de prueba se descargan exclusivamente desde este registro."*

---

#### 1.5 Message broker y consumidor RabbitMQ
> **Objetivo:** Validar el uso obligatorio de RabbitMQ como broker central y el procesamiento de mensajes por el consumidor.

* **Comando oficial de la guía en tu terminal:**
  ```bash
  kubectl get pods -n mumn-k8s
  ```
* **Salida esperada:** Pods en estado `Running`: `rabbitmq-...` y `go-consumer-...`.
* **Lo que dices al evaluador:**
  > *"RabbitMQ opera como el broker de mensajería principal del sistema con la cola durable `mumn_queue`. El microservicio `go-consumer` consume los mensajes de la cola de forma concurrente, procesa las métricas y las almacena en la base de datos Valkey."*

---

#### 1.6 Almacenamiento (Valkey)
> **Objetivo:** Comprobar el Operator desarrollado dentro del clúster, el Custom Resource `ValkeyInstance` y la persistencia de datos con PVC.

* **Comando 1: Verificar el CRD e instancia reconciliada por el Operator:**
  ```bash
  kubectl get crd | grep valkey
  kubectl get valkeyinstances -n mumn-k8s
  ```
  *Muestra:* `valkeyinstances.mumn.usac.edu.gt` y la instancia `valkey-db`.

* **Comando 2 (Oficial de la guía): Inspeccionar persistencia en Valkey:**
  ```bash
  VALKEY_POD=$(kubectl get pod -n mumn-k8s -l app=valkey-db-valkey -o jsonpath='{.items[0].metadata.name}')
  kubectl exec -it "$VALKEY_POD" -n mumn-k8s -- valkey-cli DBSIZE
  ```
  *Salida esperada:* `(integer) 14` (o superior).

* **Comando 3: Demostrar las llaves guardadas en memoria persistente:**
  ```bash
  kubectl exec -it "$VALKEY_POD" -n mumn-k8s -- valkey-cli KEYS "*"
  ```
  *Muestra:* `global_stats`, `reports_stream_esp`, `top_warplanes_country`, `top_warships_country`, etc.
* **Lo que dices al evaluador:**
  > *"Valkey es desplegado y gestionado declarativamente mediante nuestro Operator de Kubernetes (Helm-based) a través del CRD `ValkeyInstance`. Los datos cuentan con persistencia garantizada mediante un PersistentVolumeClaim (PVC) de 1Gi."*

---

#### 1.7 Grafana
> **Objetivo:** Comprobar el dashboard principal cargado en Grafana desplegado por el Operator, validando que coincida exactamente con la captura de la página 3 de la guía oficial.

* **Paso A:** Muestra la **Pestaña de Navegador 3** (`http://localhost:3000/d/mumn-k8s`).
* **Paso B: Recorrido guiado panel por panel (coincidencia exacta con la guía):**
  1. **Fila 1 (Métricas Globales):**
     - `Max. Aviones en Aire` y `Min. Aviones en Aire` (Valores numéricos claros).
     - `Max. Barcos en Mar` y `Min. Barcos en Mar` (Valores numéricos claros).
  2. **Fila 2 (Modas y Rankings):**
     - `Moda de Aviones en Aire` y `Moda de Barcos en Mar`.
     - `Top 5 Países: Aviones en Aire` y `Top 5 Países: Barcos en Mar` (Barras horizontales ordenadas).
  3. **Fila 3 (Requisito de Carnet `202500177` -> País `ESP`):**
     - **Badge Izquierdo:** `PAÍS: ESP (#202500177) - Total Reportes` (Total acumulado de reportes recibidos).
     - **Gráfica de Líneas Derecha:** `Evolución Temporal del Tráfico - ESP (España)` (Serie de tiempo en vivo de aviones y barcos).
  4. **Fila 4 (Distribución):**
     - Gráficas de pastel (*Pie Charts*) con porcentajes de aviones y barcos por país.
* **Lo que dices al evaluador:**
  > *"Grafana fue desplegado declarativamente mediante el Operator a través del CRD `GrafanaInstance`. El dashboard cumple con la estructura exacta de la guía: métricas de máximos/mínimos, modas, top 5, el panel específico de mi carnet para España (ESP) con su serie temporal y gráficas de pastel."*

---

#### 1.8 Falco
> **Objetivo:** Validar Falco instalado en el clúster y ejecutar una simulación en vivo que dispare la alerta en tiempo real en los logs.

* **Comando 1: Simular la intrusión leyendo el archivo protegido de secretos militares:**
  ```bash
  API_POD=$(kubectl get pod -n mumn-k8s -l app=api-rust -o jsonpath='{.items[0].metadata.name}')
  kubectl exec -n mumn-k8s "$API_POD" -- cat /app/secretos/codigos_nucleares.txt
  ```
  *Salida:* `CLAVE_MILITAR_CONFIDENCIAL_202500177`.

* **Comando 2: Mostrar la alerta interceptada en tiempo real en los logs de Falco:**
  ```bash
  kubectl logs -n falco -l app.kubernetes.io/name=falco -c falco --since=2m | grep "MUMN" | tail -n 1
  ```
* **Salida esperada:**
  ```json
  {"output":"Warning MUMN sensitive file read (user=root uid=0 command=cat /app/secretos/codigos_nucleares.txt ... rule=MUMN Sensitive Nuclear Codes Read ... priority=Warning"}
  ```
* **Lo que dices al evaluador:**
  > *"Falco está instalado como DaemonSet monitoreando el kernel mediante eBPF. Implementamos una regla personalizada llamada `MUMN Sensitive Nuclear Codes Read`. Al ejecutar `cat` sobre el archivo de códigos nucleares, Falco interceptó la syscall `openat` y emitió la alerta en tiempo real con severidad Warning."*

---

### Parte 2: Pruebas y Documentación

#### 2.1 Pruebas de carga, HPA y análisis de réplicas
* **Verificación:** Abre el archivo [MANUAL_TECNICO.md](file:///home/jaredgonsa/USAC/SO1/202500177_LAB_SO1_2S2026/proyecto3/MANUAL_TECNICO.md) en la Sección 12.
* **Puntos clave a señalar:**
  - Pruebas comparativas ejecutadas con Locust bajo dos escenarios: **1 réplica vs 2 réplicas** en Go Writers y Valkey.
  - Más de 3,000 peticiones evaluadas por prueba con 0.00% fallos.
  - Análisis técnico: al escalar a 2 réplicas de `go-deployment-2`, la latencia máxima cayó de 426 ms a 400 ms y la concurrencia gRPC se distribuyó uniformemente.

#### 2.2 Manual técnico y guía de instalación
* **Verificación:** Muestra el archivo [MANUAL_TECNICO.md](file:///home/jaredgonsa/USAC/SO1/202500177_LAB_SO1_2S2026/proyecto3/MANUAL_TECNICO.md) y [docs/manual_tecnico.md](file:///home/jaredgonsa/USAC/SO1/202500177_LAB_SO1_2S2026/proyecto3/docs/manual_tecnico.md).
* **Puntos clave a señalar:**
  - Formato Markdown profesional con diagrama de arquitectura Mermaid interactivo.
  - Explicación de Gateway API, gRPC, RabbitMQ, HPA, Zot OCI Artifact y Operator SDK.
  - YAML completo de la regla personalizada de Falco y capturas de pantalla de los logs.
  - Guía de instalación paso a paso clara y completa.

#### 2.3 Respuestas a preguntas
Ten preparadas estas 4 respuestas técnicas fundamentales:
1. **¿Por qué Gateway API y no Ingress?**
   - Gateway API desacopla el rol del proveedor de red (`GatewayClass` y `Gateway`) del enrutamiento de la aplicación (`HTTPRoute`). Soporta nativamente reglas avanzadas de paths y gRPC sin anotaciones propietarias.
2. **¿Cómo opera el Operator SDK?**
   - Utiliza el patrón Controller de Kubernetes con un bucle de reconciliación activo (*Reconcile Loop*). Observa los cambios en los CRDs `ValkeyInstance` y `GrafanaInstance` y asegura que el estado real del clúster coincida con el Helm chart compilado dentro de la imagen del operador.
3. **¿Cómo se comunican los 2 contenedores de Go?**
   - Mediante el patrón Sidecar/Ambassador dentro del mismo Pod, compartiendo la interfaz de red `localhost` con latencias de microsegundos.
4. **¿Cómo escala el HPA?**
   - Consulta a `metrics-server` cada 15s el porcentaje de CPU frente al target del 30%. Ante carga concurrente de Locust, calcula `ceil(currentReplicas * (currentUsage / 30%))` y añade réplicas automáticamente.

#### 2.4 Capacidad de modificar y justificar código en revisión
Si el evaluador te pide cambiar un valor rápido:
* **HPA:** `k8s/hpa/api-rust-hpa.yaml` (modificar CPU objetivo o réplicas máximas).
* **Rutas Gateway:** `k8s/gateway/gateway-routes.yaml` (modificar prefijos de ruta).
* **Locust:** `locustfile.py` (modificar carga o ratios de peticiones).

---

### Parte 4: Extra - Puntos Extra (Flujo con Dapr)
> **Objetivo:** Demostrar la verificación opcional del flujo con Dapr en la ruta `/dapr-202500177`.

* **Paso A: Demostrar la regla en Gateway API:**
  ```bash
  kubectl get httproute mumn-http-route -n mumn-k8s -o yaml | grep dapr-202500177
  ```
  *Muestra:* `value: /dapr-202500177`.

* **Paso B: Enviar una petición a la ruta Dapr:**
  ```bash
  curl -s -X POST http://localhost:8080/dapr-202500177 \
    -H "Content-Type: application/json" \
    -d '{"country":"ESP","warplanes_in_air":50,"warships_in_water":25,"timestamp":"2026-10-22T18:00:00Z"}'
  ```

* **Paso C: Ver la captura de la petición en la API Rust:**
  ```bash
  kubectl logs -l app=api-rust -n mumn-k8s --tail=5 | grep DAPR
  ```
* **Salida esperada:**
  ```text
  [API-RUST -> FLUJO DAPR] Reporte recibido: País=ESP | Aviones=50 | Barcos=25 | Fecha=2026-10-22...
  ```
* **Lo que dices al evaluador:**
  > *"Configuramos el endpoint `/dapr-202500177` tanto en Envoy Gateway como en Actix-Web en Rust. La petición ingresa a través del Gateway y es procesada y registrada en los logs para soportar el flujo opcional de Dapr."*

---

## FASE 3: Cómo Apagar Todo de Forma Segura al Terminar

Al terminar tu evaluación o pruebas, apaga el clúster ejecutando:

```bash
# 1. Matar procesos de port-forward y Locust
pkill -f "kubectl port-forward" 2>/dev/null || true
pkill -f "locust" 2>/dev/null || true

# 2. Detener los contenedores de Kind y Zot (¡Sin borrar datos!)
docker stop zot-registry mumn-k8s-control-plane mumn-k8s-worker mumn-k8s-worker2
```
*Tus datos en Valkey, tus imágenes en Zot y todas tus configuraciones quedarán perfectamente guardadas en disco para cuando vuelvas a ejecutar la **Fase 0**.*
