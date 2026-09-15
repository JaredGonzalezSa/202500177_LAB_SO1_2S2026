 # Manual tecnico

 **Proyecto:** Sonda de Kernel en C y Daemon en Go para la telemetria de contenedores  
 **Curso:** Sistemas Operativos 1  
 **Carnet:** 202500177

 ## 1. Resumen y alcance

 El sistema implementa observabilidad y gestion automatica de contenedores Linux. Un modulo de kernel en C publica una instantanea JSON en `/proc`; un daemon en Go consume esa instantanea, la relaciona con los PIDs de Docker y escribe metricas en Valkey; una sonda eBPF observa las llamadas `sys_enter_kill`; y Grafana visualiza los datos.

 El alcance cubre los criterios tecnicos principales de la rubrica: compilacion, carga y descarga de un modulo, interfaz `/proc`, parseo en Go, comunicacion con Valkey, intercepcion eBPF, generacion de carga y dashboard.

 ## 2. Arquitectura

 ```mermaid
flowchart TB
    subgraph KS[Kernel space]
        T[task_struct / lista de procesos]
        M[Modulo sysinfo.c]
        K[sys_enter_kill tracepoint]
        B[Perf buffer BCC]
        
        T --> M
        K --> B
    end

    subgraph US[User space]
        P[/proc/continfo_pr2_so1_202500177\]
        D[Daemon Go]
        S[sonda.py]
        J[Cronjob cada minuto]
        H[generador.sh]
        X[Docker Engine]
        R[(Valkey)]
        F[Grafana]
    end

    %% Relaciones entre Kernel y User Space
    M -->|JSON bajo demanda| P
    P -->|os.ReadFile + json.Unmarshal| D
    B --> S
    S -->|stdout CSV: emisor,receptor,señal| D
    
    %% Flujo de la Syscall (El Daemon provoca el evento que captura el Tracepoint)
    D -->|syscall.Kill SIGTERM| K

    %% Relaciones internas de User Space
    D -->|Docker SDK| X
    J --> H
    H -->|docker run x5| X
    D -->|SET, LPUSH, INCR| R
    R -->|Redis datasource| F
 ```

 ### 2.1 Secuencia de una eliminacion

 ```mermaid
 sequenceDiagram
	 participant Cron
	 participant Docker
	 participant Kernel as Modulo/eBPF
	 participant Go
	 participant Valkey

	 Cron->>Docker: Crear cinco contenedores
	 Go->>Kernel: Leer archivo /proc
	 Go->>Docker: Listar e inspeccionar contenedores
	 Go->>Go: Cruzar PID, RSS y CPU
	 Go->>Kernel: syscall.Kill(pid, SIGTERM)
	 Kernel-->>Go: eBPF: pid_emisor,pid_receptor,15
	 Go->>Valkey: INCR total_contenedores_eliminados
	 Go->>Valkey: LPUSH ebpf_event_time timestamp
	 Go->>Docker: ContainerRemove(Force=true)
 ```

 ## 3. Modulo de kernel

 El archivo `kernel_module/sysinfo.c` define el modulo `sysinfo` y crea la entrada:

 ```text
 /proc/continfo_pr2_so1_202500177
 ```

 ### 3.1 Compilacion

 El `Makefile` usa el sistema de build externo del kernel:

 ```make
 obj-m += sysinfo.o
 make -C /lib/modules/$(uname -r)/build M=$(PWD) modules
 ```

 Esto genera `sysinfo.ko`, ligado a la version del kernel activo.

 ### 3.2 Recoleccion de RAM

 `si_meminfo()` obtiene `totalram`, `freeram` y `mem_unit`. El modulo convierte los valores a MB y calcula:

 ```text
 used = total - free
 ```

 Esta implementacion reporta memoria libre estricta (`freeram`); no calcula `MemAvailable`, que incluye cache recuperable.

 ### 3.3 Iteracion de procesos

 `for_each_process(task)` recorre la lista global de `task_struct`. Para cada proceso se publican:

 - `pid`: PID del proceso.
 - `name`: `task->comm`.
 - `vsz`: `task->mm->total_vm`, convertido a KB.
 - `rss`: `get_mm_rss(task->mm)`, convertido a KB.
 - `mem_pct`: RSS relativo a la RAM total, sin decimales.
 - `cpu_pct`: suma de `task->utime + task->stime`.

 Aunque el campo se llama `cpu_pct` para cumplir el esquema del proyecto, el valor actual es tiempo de CPU acumulado en ticks, no un porcentaje normalizado entre dos muestras. El enunciado permite conservar un valor grande proveniente de los calculos del kernel.

 ### 3.4 Interfaz `/proc`

 La salida se escribe con `seq_file` y se expone como JSON. Se usa `proc_ops` con `seq_read`, `seq_lseek` y `single_release`, y la entrada se elimina en `limpiar_modulo()`.

 Ejemplos de validacion:

 ```bash
 make
 sudo insmod sysinfo.ko
 cat /proc/continfo_pr2_so1_202500177 | python3 -m json.tool
 sudo rmmod sysinfo
 ```

 ## 4. Generador de carga y Compose

 ### 4.1 `generador.sh`

 El script ejecuta un ciclo de cinco iteraciones. En cada una elige un tipo aleatorio:

 | Tipo | Implementacion | Objetivo |
 |---|---|---|
 | Alto RAM | `roldyoran/go-client` | Presionar memoria |
 | Alto CPU | `alpine` con `bc` y bucle | Generar carga computacional |
 | Bajo | `alpine sleep 240` | Servir como carga minima |

 El nombre de cada contenedor incluye un UUID corto. La politica de cron definida por Go ejecuta el script cada minuto.

 ### 4.2 Docker Compose

 `go_daemon/docker-compose.yml` levanta:

 - `valkey_db`, basado en `valkey/valkey:7.2`, con puerto `6379` y volumen `valkey_data`.
 - `grafana_dashboard`, basado en `grafana/grafana:latest`, con puerto `3000` y dependencia de Valkey.

 El daemon excluye ambos nombres del algoritmo de balanceo para no eliminar la infraestructura de observabilidad.

 ## 5. Daemon en Go

 ### 5.1 Inicio y ciclo de vida

 `main()` realiza la inicializacion automatica, registra `os.Interrupt` y `SIGTERM`, conecta a Valkey y Docker, inicia la goroutine eBPF y crea un ticker de 20 segundos.

 `inicializarEntorno()` ejecuta `docker-compose up -d`, carga el modulo con `sudo insmod` y registra el cronjob. `limpiarEntorno()` ejecuta `crontab -r` y `sudo rmmod sysinfo`.

 La limpieza es intencionalmente simple, pero `crontab -r` elimina el crontab completo del usuario; esto debe advertirse durante una defensa y en una instalacion de produccion se deberia reemplazar por una eliminacion selectiva de la entrada creada por el daemon.

 ### 5.2 Parseo y persistencia

 Go deserializa el archivo con las estructuras `RamInfo`, `ProcessInfo` y `SysInfo`. En cada ciclo escribe:

 ```text
 ram_total, ram_free, ram_used
 ram_history_time, ram_history_value
 ```

 Las listas de historial se recortan a 100 elementos mediante `LTRIM`.

 ### 5.3 Asociacion Docker-kernel

 Para cada contenedor activo, el SDK ejecuta `ContainerInspect` y obtiene `State.Pid`. Ese PID se busca en `sysInfo.Procesos`; el RSS y el valor de CPU encontrados alimentan la clasificacion y los rankings.

 La clasificacion implementada es:

 ```text
 alto si RSS > 8000 KB o cpu_pct > 50000000
 bajo en cualquier otro caso
 ```

 Si hay mas de tres bajos, se eliminan `len(bajos) - 3`. Si hay mas de dos altos, se eliminan `len(altos) - 2`.

 ### 5.4 Rankings Top 5

 `statsList` se ordena dos veces con `sort.Slice`: una por RSS descendente y otra por CPU descendente. Los primeros cinco elementos de cada orden se serializan con `json.Marshal` y se guardan en `top5_ram` y `top5_cpu`.

 Esta eleccion evita depender de la respuesta alternada de `HGETALL` en algunos plugins de Grafana. El dashboard debe usar `GET` y la transformacion **Extract fields -> JSON**.

 ## 6. Observabilidad eBPF

 `ebpf/sonda.py` usa BCC para compilar e insertar un programa eBPF definido en C. El programa se conecta al tracepoint:

 ```text
 tracepoint/syscalls/sys_enter_kill
 ```

 En cada evento obtiene:

 - PID emisor mediante `bpf_get_current_pid_tgid() >> 32`.
 - PID receptor desde `args->pid`.
 - Senal desde `args->sig`.

 El callback de Python filtra SIGTERM (15) y SIGKILL (9), y envia CSV por stdout. Go lee ese stdout con `bufio.Scanner`.

 ### 6.1 Confirmacion real

 Antes de llamar `syscall.Kill`, Go registra el PID en `esperandoConfirmacion`, protegido por `sync.Mutex`. Cuando eBPF informa un PID receptor coincidente, Go incrementa `total_contenedores_eliminados`, registra el timestamp y elimina la entrada pendiente. Esta es la razon por la que el panel eBPF representa confirmaciones observadas por el kernel y no solo intentos de eliminacion.

 La eliminacion Docker se solicita con `ContainerRemove(... Force: true)` despues de enviar la senal. La contabilidad del evento, sin embargo, depende de la coincidencia observada por eBPF.

 ## 7. Modelo de datos para Grafana

 ```mermaid
 erDiagram
	 VALKEY ||--o{ RAM_HISTORY : stores
	 VALKEY ||--o{ EBPF_EVENTS : stores
	 VALKEY ||--o{ TOP5 : stores
	 VALKEY {
		 string ram_total
		 string ram_free
		 string ram_used
		 integer total_contenedores_eliminados
	 }
	 RAM_HISTORY {
		 list ram_history_time
		 list ram_history_value
	 }
	 EBPF_EVENTS {
		 list ebpf_event_time
	 }
	 TOP5 {
		 json top5_ram
		 json top5_cpu
	 }
 ```

 ## 8. Seguridad, permisos y limites

 - Cargar o descargar modulos requiere privilegios administrativos.
 - BCC/eBPF requiere permisos de tracing y compatibilidad con el kernel.
 - El daemon envia `SIGTERM` a PIDs obtenidos de Docker; el acceso puede estar condicionado por namespaces y permisos.
 - Las llamadas a Docker y Valkey se ejecutan sin comprobar todos los valores retornados; una version de produccion deberia validar cada error.
 - El JSON del modulo enumera procesos del sistema y por eso puede ser grande; `seq_file` evita reservar un buffer fijo grande.
 - El programa debe detenerse con `Ctrl+C` para activar la limpieza del cron y del modulo.

 ## 9.Evidencias documentales

 ![Entorno de desarrollo](1_entorno_desarrollo.png)

 **1. Entorno:** evidencia el host Linux y las herramientas desde las que se compila y ejecuta el proyecto.

 ![Modulo funcional y RAM](2_modulo_funcional_RAM.png)

 **2. Modulo:** evidencia que el modulo de kernel fue construido/cargado y que produce informacion de memoria.

 ![Generacion de contenedores](3_generacion_containers.png)

 **3. Carga:** muestra la ejecucion del script y los cinco contenedores que alimentan la prueba.

 ![Valkey y Grafana](4_grafana_valkey.png)

 **4. Infraestructura:** evidencia los servicios de almacenamiento y visualizacion ejecutandose en Docker.

 ![Grafana](5_grafana.png)

 **5. Dashboard:** documenta la configuracion de paneles y consultas.

 ![Lecturas RAM](6_lecturas_ram.png)

 **6. Lecturas:** confirma la salida de RAM y las muestras utilizadas por Go.

 ![Balanceo](7_balanceo.png)

 **7. Politica:** muestra el conteo de altos/bajos y la eliminacion de excedentes.

 ![eBPF](8_eBPF.png)

 **8. eBPF:** evidencia la captura de senales de terminacion y su recepcion por el daemon.

 ![Conexion Redis](9_redis_connection.png)

 **9. Valkey en Grafana:** evidencia la fuente de datos usada para consultar metricas.

 ![Dashboard final](10_dashboard.png)

 **10. Resultado final:** integra memoria, historial, rankings, eliminaciones y contador eBPF en una sola vista.