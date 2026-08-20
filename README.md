# Proyecto 1 - Sistemas Operativos 1

**Estudiante:** Carlos Alfonzo Jared González Sagastume
**Carnet:** 202500177
**Curso:** Sistemas Operativos 1, Segundo Semestre 2026

---

## Descripción del Proyecto

Este repositorio contiene el código fuente y la configuración necesaria para desplegar un entorno virtualizado basado en microservicios. El sistema utiliza **KVM** para virtualizar tres máquinas (VMs), cada una con un runtime de contenedores distinto (**Docker, Containerd y Podman**). Contiene tres APIs desarrolladas en **Go** que se comunican entre sí a través de una red virtual privada y utilizan **Zot** como registro privado de imágenes.

---

## Requisitos Previos (Infraestructura)

Para que este proyecto funcione correctamente, la infraestructura de red KVM debe estar configurada con las siguientes IPs estáticas:

* **VM1 (Containerd):** `192.168.122.2`
* **VM2 (Podman):** `192.168.122.173`
* **VM3 (Docker & Zot):** `192.168.122.3`

---

## Guía de Instalación y Despliegue

### 1. Clonar el Repositorio

Para obtener el código fuente de las APIs, ingresa a tu máquina principal (o a la VM3 encargada de compilar) y ejecuta:

```bash
git clone https://github.com/JaredGonzalezSa/202500177_LAB_SO1_2S2026.git
cd 202500177_LAB_SO1_2S2026
```

### 2. Configurar el Registro Zot (VM3)

Asegúrate de que Docker esté instalado en la VM3 (`192.168.122.3`) y ejecuta el contenedor de Zot en el puerto 5000:

```bash
docker run -d -p 5000:5000 --name zot-registry --restart unless-stopped ghcr.io/project-zot/zot-linux-amd64:latest
```

### 3. Construcción de Imágenes (VM3)

Dentro de la carpeta del proyecto clonado, utilizamos Docker para compilar el código de Go utilizando la técnica de *Multi-stage build* para minimizar el peso de las imágenes. Ejecuta los siguientes comandos exactos:

```bash
# Construir imagen para API 1
docker build -t 192.168.122.3:5000/api1-202500177 ./vm1_containerd/api1

# Construir imagen para API 2
docker build -t 192.168.122.3:5000/api2-202500177 ./vm1_containerd/api2

# Construir imagen para API 3
docker build -t 192.168.122.3:5000/api3-202500177 ./vm2_podman/api3
```

### 4. Empujar Imágenes al Registro (VM3)

Una vez construidas, se suben al registro local de Zot para que las otras máquinas puedan descargarlas:

```bash
docker push 192.168.122.3:5000/api1-202500177
docker push 192.168.122.3:5000/api2-202500177
docker push 192.168.122.3:5000/api3-202500177
```

## Ejecución de Contenedores

### En la VM1 (Containerd)

La VM1 aloja las APIs 1 y 2. Ingresa a la VM1 (`192.168.122.2`) y ejecuta los siguientes comandos para descargar las imágenes mediante HTTP plano y ejecutarlas exponiendo los puertos en la red del host:

```bash
# 1. Descargar las imágenes desde Zot
sudo ctr images pull --plain-http 192.168.122.3:5000/api1-202500177:latest
sudo ctr images pull --plain-http 192.168.122.3:5000/api2-202500177:latest

# 2. Ejecutar los contenedores en segundo plano
sudo ctr run -d --net-host 192.168.122.3:5000/api1-202500177:latest api1-202500177
sudo ctr run -d --net-host 192.168.122.3:5000/api2-202500177:latest api2-202500177
```

### En la VM2 (Podman)

La VM2 aloja la API 3. Ingresa a la VM2 (`192.168.122.173`) y utiliza Podman saltando la validación TLS para conectarse al registro local:

```bash
# 1. Descargar la imagen
podman pull --tls-verify=false 192.168.122.3:5000/api3-202500177:latest

# 2. Ejecutar el contenedor
podman run -d --network host --name api3-202500177 192.168.122.3:5000/api3-202500177:latest
```

## Pruebas de Funcionamiento

Una vez que todos los contenedores estén en ejecución, se puede validar la integridad de la red y la comunicación cruzada utilizando `curl`.

**Probar estado de salud (Health Check):**

```bash
curl -s http://192.168.122.2:8080/health
```

**Probar comunicación cruzada (Ejemplo: API 1 contactando a API 3):**

```bash
curl -s http://192.168.122.2:8080/api1/202500177/call-api3
```

*(Deberá retornar un JSON indicando* *`"connection": true`**).*