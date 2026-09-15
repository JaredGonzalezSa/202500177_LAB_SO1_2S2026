 # Manual de usuario y guia de instalacion

 **Proyecto:** Sonda de Kernel en C y Daemon en Go para la telemetria de contenedores  
 **Curso:** Sistemas Operativos 1  
 **Carnet:** 202500177  
 **Repositorio:** `202500177_LAB_SO1_2S2026/proyecto2`

 ## 1. Proposito

 Este manual explica como preparar, iniciar, observar y detener el sistema implementado. El proyecto combina un modulo cargable de Linux en C, una sonda eBPF en Python/BCC, un daemon en Go, un generador de carga en Bash, Docker, Valkey y Grafana.

 El flujo de uso es el siguiente:

 ```mermaid
flowchart LR
    U[Usuario] --> G[Daemon Go]
    G --> C[Docker Compose]
    G --> K[Modulo Kernel]
    G --> E[Sonda eBPF]
    K --> P[/proc/continfo_pr2_so1_202500177/]
    P --> G
    E --> G
    G --> V[("Valkey :6379")]
    V --> F["Grafana :3000"]
    J[Cronjob] --> L[generador.sh]
    L --> C
 ```

 ## 2. Requisitos

 El sistema debe ejecutarse en Linux nativo, preferiblemente Ubuntu, con permisos administrativos. Se requieren:

 - GCC, `make`, `build-essential` y las cabeceras del kernel en ejecucion.
 - Go compatible con la version declarada en `go_daemon/go.mod`.
 - Docker Engine y `docker-compose` o el comando equivalente disponible en el sistema.
 - Python 3, BCC (`python3-bpfcc`/`bpfcc-tools`, segun la distribucion) y soporte eBPF.
 - Un usuario con acceso a Docker y posibilidad de ejecutar `sudo`.
 - Acceso a Internet durante la primera ejecucion para descargar imagenes Docker.

 Verifique versiones antes de iniciar:

 ```bash
 uname -r
 gcc --version
 make --version
 go version
 docker --version
 docker-compose --version
 python3 --version
 ```

 ## 3. Estructura del proyecto

 ```text
 proyecto2/
 ├── cronjob/generador.sh
 ├── ebpf/sonda.py
 ├── go_daemon/main.go
 ├── go_daemon/go.mod
 ├── go_daemon/docker-compose.yml
 ├── kernel_module/Makefile
 ├── kernel_module/sysinfo.c
 └── docs/
 ```

 ## 4. Instalacion

 ### 4.1 Construir el modulo de kernel

 Desde la raiz del proyecto:

 ```bash
 cd kernel_module
 make
 ls -l sysinfo.ko
 ```

 El archivo `sysinfo.ko` debe corresponder al kernel mostrado por `uname -r`. Si se cambia de kernel, vuelva a ejecutar `make`.

 ### 4.2 Preparar el generador

 ```bash
 cd ../cronjob
 chmod +x generador.sh
 ```

 El script crea cinco contenedores por ejecucion y selecciona aleatoriamente uno de tres perfiles: alto consumo de RAM, alto consumo de CPU o bajo consumo.

 ### 4.3 Descargar dependencias de Go y compilar el daemon

 ```bash
 cd ../go_daemon
 go mod download
 go build -o daemon main.go
 ```

 Antes de ejecutar, confirme que las rutas relativas usadas por `main.go` sean correctas. El binario se debe ejecutar desde `go_daemon`, porque el daemon invoca `../ebpf/sonda.py`, `../kernel_module/sysinfo.ko` y el `docker-compose.yml` del directorio actual.

 ## 5. Inicio del sistema

 Limpie el cron del usuario antes de una prueba controlada, especialmente si quedaron entradas de ejecuciones anteriores:

 ```bash
 crontab -l
 crontab -r
 ```

 > **Advertencia:** `crontab -r` elimina todas las tareas del cron del usuario actual. No lo ejecute en un usuario que tenga otros cronjobs que desee conservar.

 Inicie el daemon desde `go_daemon`:

 ```bash
 sudo ./daemon
 ```

 Durante el arranque, Go intenta realizar estas acciones:

 1. Levantar Valkey y Grafana mediante `docker-compose up -d`.
 2. Cargar `../kernel_module/sysinfo.ko` con `insmod`.
 3. Registrar el cronjob que ejecuta `cronjob/generador.sh` cada minuto.
 4. Conectarse a Valkey en `localhost:6379` y a Docker mediante el SDK.
 5. Iniciar la sonda eBPF en una goroutine.
 6. Ejecutar el analisis cada 20 segundos.

 La primera ejecucion puede tardar mientras Docker descarga `valkey/valkey:7.2`, `grafana/grafana:latest`, `alpine` y `roldyoran/go-client`.

 ## 6. Comprobaciones de arranque

 En otra terminal, compruebe los servicios:

 ```bash
 docker ps
 curl http://localhost:3000
 cat /proc/continfo_pr2_so1_202500177
 redis-cli -h localhost -p 6379 PING
 crontab -l
 ```

 La interfaz de `/proc` debe devolver un JSON con `ram` y `procesos`. Valkey debe responder `PONG` y el cron debe mostrar una entrada `* * * * *` apuntando a `generador.sh`.

 ## 7. Grafana y dashboard

 Abra `http://localhost:3000`. El archivo Compose define la contrasena inicial del usuario `admin` como `admin`; Grafana puede solicitar cambiarla al primer ingreso.

 Configure la fuente Redis/Valkey con:

 - **Host:** `valkey:6379` si Grafana consulta desde la red Docker.
 - **Base de datos:** `0`.
 - **TLS:** desactivado para esta instalacion local.

 El dashboard debe mostrar, como minimo:

 - RAM total.
 - RAM libre y usada.
 - Evolucion temporal de RAM usada.
 - Contenedores eliminados.
 - Top 5 por RAM.
 - Top 5 por CPU.
 - Contador de eventos eBPF.

 ### 7.1 Consultas principales

 El daemon escribe las siguientes claves en Valkey:

 | Clave | Tipo | Uso |
 |---|---|---|
 | `ram_total` | String numerico | RAM total en MB |
 | `ram_free` | String numerico | RAM libre en MB |
 | `ram_used` | String numerico | RAM usada en MB |
 | `ram_history_time` | Lista | Timestamps de muestras |
 | `ram_history_value` | Lista | RAM usada por muestra |
 | `total_contenedores_eliminados` | String numerico | Confirmaciones eBPF |
 | `ebpf_event_time` | Lista | Timestamps de terminaciones confirmadas |
 | `top5_ram` | JSON | IDs y RSS de los cinco mayores consumos |
 | `top5_cpu` | JSON | IDs y tiempo CPU de los cinco mayores valores |

 Para comprobar el contador del panel **eBPF EVENT COUNTER**, use:

 ```text
 GET total_contenedores_eliminados
 ```

 El panel debe ser de tipo **Stat**, con prefijo `TOTAL EVENTS: ` y color morado. El valor solo aumenta cuando Go recibe desde eBPF una señal de terminacion cuyo PID coincide con un contenedor pendiente.

 Para los paneles Top 5, el daemon actual guarda un JSON en Valkey. La consulta es `GET top5_ram` o `GET top5_cpu`; la transformacion **Extract fields** con formato JSON permite convertir el objeto en campos graficables.

 ## 8. Ciclo de operacion

 Cada minuto, el cron ejecuta el generador y este crea cinco contenedores. Cada 20 segundos, Go:

 1. Lee `/proc/continfo_pr2_so1_202500177`.
 2. Deserializa el JSON.
 3. Lista e inspecciona contenedores Docker.
 4. Cruza el PID principal de cada contenedor con los procesos del kernel.
 5. Clasifica como alto si `RSS > 8000` o `cpu_pct > 50000000`; de lo contrario, lo clasifica como bajo.
 6. Conserva como maximo tres bajos y dos altos, eliminando excedentes.
 7. Actualiza metricas y rankings en Valkey.

 El contenedor `grafana_dashboard` y el contenedor `valkey_db` se excluyen del balanceo.

 ## 9. Apagado seguro

 Detenga el daemon en su terminal con:

 ```text
 Ctrl+C
 ```

 El manejador de senales de Go intenta eliminar el cronjob y descargar el modulo con `rmmod`. Despues compruebe:

 ```bash
 crontab -l
 ls /proc/continfo_pr2_so1_202500177
 docker ps
 ```

 Si desea detener tambien Grafana y Valkey, hagalo desde `go_daemon`:

 ```bash
 docker-compose down
 ```

 Los datos persistentes de Valkey permanecen en el volumen `valkey_data` salvo que se elimine explicitamente.

 ## 10. Evidencias del funcionamiento

 ### Entorno de desarrollo

 ![Entorno de desarrollo](1_entorno_desarrollo.png)

 Muestra el entorno Linux utilizado para ejecutar el proyecto y sirve como evidencia de que la compilacion y las pruebas se realizaron sobre el host.

 ### Modulo y memoria RAM

 ![Modulo funcional y RAM](2_modulo_funcional_RAM.png)

 Evidencia la carga o consulta inicial del modulo y la disponibilidad de las metricas de memoria requeridas.

 ![Lecturas de RAM](6_lecturas_ram.png)

 Muestra las lecturas producidas por el modulo para RAM total, libre y usada.

 ### Generacion y balanceo

 ![Generacion de contenedores](3_generacion_containers.png)

 Evidencia la ejecucion del generador y la creacion de cinco contenedores de prueba.

 ![Balanceo](7_balanceo.png)

 Muestra la clasificacion de contenedores y la eliminacion de excedentes para conservar la politica de tres bajos y dos altos.

 ### Valkey y Grafana

 ![Valkey y Grafana](4_grafana_valkey.png)

 Evidencia el stack de observabilidad levantado con Docker Compose y la comunicacion entre sus servicios.

 ![Configuracion de Grafana](5_grafana.png)

 Muestra la configuracion del dashboard y sus visualizaciones.

 ![Conexion Redis/Valkey](9_redis_connection.png)

 Documenta la fuente de datos utilizada por Grafana para consultar las claves escritas por Go.

 ### eBPF y dashboard final

 ![Eventos eBPF](8_eBPF.png)

 Evidencia la sonda adjunta al tracepoint `sys_enter_kill` y el flujo de eventos de terminacion que Go consume por stdout.

 ![Dashboard final](10_dashboard.png)

 Presenta la vista consolidada: memoria, historial, eliminaciones, rankings y el contador de eventos eBPF.