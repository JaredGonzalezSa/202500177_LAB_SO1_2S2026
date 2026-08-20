# MANUAL TECNICO - PROYECTO 1

Universidad de San Carlos de Guatemala (USAC)  
Facultad de Ingenieria - Ingenieria en Ciencias y Sistemas  
Curso: Sistemas Operativos 1  
Proyecto: Desarrollo, Conexion y Gestion de Contenedores en Entornos Virtualizados  
Estudiante: Carlos Alfonzo Jared Gonzalez Sagastume  
Carnet: 202500177

---

## 1. Resumen Ejecutivo

Este proyecto implementa una arquitectura distribuida y virtualizada en Linux usando KVM con tres maquinas virtuales. Sobre estas VMs se desplegaron tres APIs en Go, cada una contenerizada con runtimes diferentes segun requerimiento del enunciado:

- VM1: Containerd (API1 y API2)
- VM2: Podman (API3)
- VM3: Docker (registro privado Zot)

La solucion incluye:

- Desarrollo de APIs REST en Go
- Endpoints /health y endpoints de comunicacion cruzada
- Construccion de imagenes con Dockerfile
- Registro privado de imagenes en Zot
- Push/Pull de imagenes entre VMs
- Validacion funcional completa con evidencia

---

## 2. Objetivo del Proyecto

Diseñar e implementar un entorno funcional de microservicios contenerizados en VMs, cumpliendo los criterios tecnicos y de evaluacion del laboratorio:

- Uso obligatorio de Go y KVM
- Uso correcto de Docker, Containerd y Podman en VMs separadas
- Registro Zot funcional
- Comunicacion API-API por REST/HTTP
- Documentacion tecnica y guia de instalacion

---

## 3. Arquitectura Implementada

### 3.1 Distribucion de Infraestructura

| Maquina Virtual | Runtime | Contenedores |
|---|---|---|
| VM1 | Containerd | API1, API2 |
| VM2 | Podman | API3 |
| VM3 | Docker | Zot Registry |

### 3.2 Topologia Logica

```mermaid
flowchart LR
		HOST[Host Linux con KVM]
		VM1[VM1 - 192.168.122.2\nContainerd\nAPI1:8080 API2:8081]
		VM2[VM2 - 192.168.122.173\nPodman\nAPI3:8082]
		VM3[VM3 - 192.168.122.3\nDocker\nZot:5000]

		HOST --> VM1
		HOST --> VM2
		HOST --> VM3

		VM1 --> VM3
		VM2 --> VM3
		VM1 <--> VM2
```

### 3.3 Direccionamiento IP Final

Se trabajo con red NAT de KVM (192.168.122.0/24) y se valido direccionamiento final:

- VM1: 192.168.122.2
- VM2: 192.168.122.173
- VM3: 192.168.122.3

---

## 4. Desarrollo de APIs en Go

Las APIs se implementaron con net/http y encoding/json en Go, cumpliendo el formato exigido por el enunciado.

### 4.1 Endpoints implementados

API1

- GET /health
- GET /api1/202500177/call-api2
- GET /api1/202500177/call-api3

API2

- GET /health
- GET /api2/202500177/call-api1
- GET /api2/202500177/call-api3

API3

- GET /health
- GET /api3/202500177/call-api1
- GET /api3/202500177/call-api2

### 4.2 Estructura JSON /health

```json
{
	"status": "UP",
	"message": "API# is Ready",
	"timestamp": "RFC3339",
	"VM": 1,
	"carnet": "202500177"
}
```

### 4.3 Estructura JSON /call-api#

```json
{
	"apiname": "API#",
	"message": "The API# located on the VM# is working",
	"connection": true,
	"carnet": "202500177"
}
```

En caso de error de comunicacion se responde con:

- message: ERROR: The API# located on the VM# is not working
- connection: false

---

## 5. Contenerizacion y Construccion de Imagenes

Cada API cuenta con su Dockerfile en su carpeta correspondiente:

- vm1_containerd/api1/Dockerfile
- vm1_containerd/api2/Dockerfile
- vm2_podman/api3/Dockerfile

Se construyeron imagenes con nomenclatura requerida:

- api1-202500177
- api2-202500177
- api3-202500177

Comandos de construccion (VM3):

```bash
docker build -t 192.168.122.3:5000/api1-202500177 ./vm1_containerd/api1
docker build -t 192.168.122.3:5000/api2-202500177 ./vm1_containerd/api2
docker build -t 192.168.122.3:5000/api3-202500177 ./vm2_podman/api3
```

---

## 6. Registro Privado Zot

En VM3 se levanto Zot en puerto 5000 para almacenar imagenes privadas.

Comando de despliegue de Zot:

```bash
docker run -d -p 5000:5000 --name zot-registry --restart unless-stopped ghcr.io/project-zot/zot-linux-amd64:latest
```

Push de imagenes a Zot:

```bash
docker push 192.168.122.3:5000/api1-202500177
docker push 192.168.122.3:5000/api2-202500177
docker push 192.168.122.3:5000/api3-202500177
```

Verificacion de catalogo:

```bash
curl -s http://localhost:5000/v2/_catalog | jq .
```

---

## 7. Despliegue en Runtimes Objetivo

### 7.1 VM1 (Containerd) - API1 y API2

```bash
sudo ctr images pull --plain-http 192.168.122.3:5000/api1-202500177:latest
sudo ctr images pull --plain-http 192.168.122.3:5000/api2-202500177:latest

sudo ctr run -d --net-host 192.168.122.3:5000/api1-202500177:latest api1-202500177
sudo ctr run -d --net-host 192.168.122.3:5000/api2-202500177:latest api2-202500177
```

### 7.2 VM2 (Podman) - API3

```bash
podman pull --tls-verify=false 192.168.122.3:5000/api3-202500177:latest
podman run -d --network host --name api3-202500177 192.168.122.3:5000/api3-202500177:latest
```

---

## 8. Flujo de Comunicacion Cruzada

### 8.1 Logica funcional

1. Cliente llama endpoint /apiX/202500177/call-apiY
2. API origen construye solicitud HTTP a /health de API destino
3. Si responde HTTP 200 y status UP -> connection true
4. Si falla conexion/timeout/codigo no 200 -> connection false

### 8.2 Pruebas finales ejecutadas

```bash
curl -s http://192.168.122.2:8080/api1/202500177/call-api3 | jq .
curl -s http://192.168.122.2:8081/api2/202500177/call-api1 | jq .
curl -s http://192.168.122.173:8082/api3/202500177/call-api2 | jq .
```

Resultado validado: connection=true en las tres rutas de prueba final.

---

## 9. Evidencia Fotografica del Proyecto

### Evidencia 1: Validacion Host y KVM

<img src="capturas/1_validacion_host_kvm.png" alt="1_validacion_host_kvm" width="100%">

### Evidencia 2: Estado de Containerd en VM1

<img src="capturas/2_vm1_containerd.png" alt="2_vm1_containerd" width="100%">

### Evidencia 3: Validacion Podman en VM2

<img src="capturas/3_vm2_podman.png" alt="3_vm2_podman" width="100%">

### Evidencia 4: Validacion Docker en VM3

<img src="capturas/4_vm3_docker.png" alt="4_vm3_docker" width="100%">

### Evidencia 5: Zot corriendo en VM3

<img src="capturas/5_vm3_zot_registry.png" alt="5_vm3_zot_registry" width="100%">

### Evidencia 6: Catalogo Zot con imagenes

<img src="capturas/6_vm3_zot_imagenes.png" alt="6_vm3_zot_imagenes" width="100%">

### Evidencia 7: Contenedores activos en VM1 (Containerd)

<img src="capturas/7_vm1_contenedores_activos.png" alt="7_vm1_contenedores_activos" width="100%">

### Evidencia 8: Endpoints /health en VM1

<img src="capturas/8_vm1_health_endpoints.png" alt="8_vm1_health_endpoints" width="100%">

### Evidencia 9: Contenedor activo en VM2 (Podman)

<img src="capturas/9_vm2_podman_ps.png" alt="9_vm2_podman_ps" width="100%">

### Evidencia 10: Prueba final de comunicacion cruzada

<img src="capturas/10_final_curl_tests.png" alt="10_final_curl_tests" width="100%">

### Evidencia adicional: Direccionamiento IP final

VM1:

<img src="IP_Info/Screenshot_VM1-Containerd_2026-08-20_10:37:54.png" alt="vm1_ip" width="100%">

VM2:

<img src="IP_Info/Screenshot_VM2-Podman_2026-08-20_10:38:22.png" alt="vm2_ip" width="100%">

VM3:

<img src="IP_Info/Screenshot_VM3-Docker_2026-08-20_10:38:29.png" alt="vm3_ip" width="100%">

---