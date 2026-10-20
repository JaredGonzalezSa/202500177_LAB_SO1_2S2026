# Proyecto 3 - M.U.M.N.K8s

Proyecto de Sistemas Operativos 1 para monitorear unidades militares mediante
Kubernetes. Esta guía corresponde **exclusivamente al Proyecto 3**.

- Carnet: `202500177`
- País asignado: `ESP`
- Namespace de la aplicación: `mumn-k8s`
- Namespace del Operator: `mumn-operator-system`
- Registry local: `zot-registry:5000`

## 1. Requisitos

Instalar y tener disponibles:

```bash
docker
kubectl
kind
helm
curl
python3
```

Locust se instala en el entorno virtual incluido:

```bash
cd /home/jaredgonsa/USAC/SO1/202500177_LAB_SO1_2S2026/proyecto3
python3 -m venv venv-locust
./venv-locust/bin/pip install locust
```

La secuencia siguiente debe ejecutarse desde el directorio padre, porque
`k8s/kind-config.yaml` usa rutas relativas a `proyecto3/`:

```bash
cd /home/jaredgonsa/USAC/SO1/202500177_LAB_SO1_2S2026
export P3="$PWD/proyecto3"
```

## 2. Apagar y limpiar el entorno local

Estos comandos eliminan únicamente el clúster Kind y el contenedor Zot del
Proyecto 3. No eliminan otros contenedores Docker ni archivos del repositorio.

```bash
kind delete cluster --name mumn-k8s || true
docker rm -f zot-registry 2>/dev/null || true
```

## 3. Levantar Zot desde cero

Zot es el registry usado por las imágenes de Kubernetes. El usuario y
contraseña configurados en `proyecto3/zot/auth/htpasswd` son `admin/admin123`.

```bash
docker run -d --name zot-registry \
  --network bridge \
  -p 5000:5000 \
  -v "$P3/zot/config.json:/etc/zot/config.json:ro" \
  -v "$P3/zot/certs:/etc/zot/certs:ro" \
  -v "$P3/zot/auth:/etc/zot/auth:ro" \
  -v "$P3/zot/data:/var/lib/registry" \
  ghcr.io/project-zot/zot-linux-amd64:latest

curl -k -u admin:admin123 https://localhost:5000/v2/
```

La respuesta esperada del último comando es `{}`.

## 4. Crear el clúster Kind

```bash
kind create cluster \
  --name mumn-k8s \
  --config "$P3/k8s/kind-config.yaml"

docker network connect kind zot-registry
kubectl cluster-info
kubectl get nodes -o wide
```

El registry debe poder resolverse desde los nodos:

```bash
docker inspect zot-registry --format '{{.NetworkSettings.Networks.kind.IPAddress}}'
docker exec mumn-k8s-control-plane getent hosts zot-registry
```

## 5. Publicar las imágenes en Zot

Primero se publican las imágenes externas usadas por los manifiestos:

```bash
docker pull grafana/grafana:11.2
docker tag grafana/grafana:11.2 zot-registry:5000/grafana:11.2
docker push zot-registry:5000/grafana:11.2

docker pull valkey/valkey:7.2
docker tag valkey/valkey:7.2 zot-registry:5000/valkey:7.2
docker push zot-registry:5000/valkey:7.2

docker pull rabbitmq:3-management
docker tag rabbitmq:3-management zot-registry:5000/rabbitmq:3-management
docker push zot-registry:5000/rabbitmq:3-management
```

Después se construyen las imágenes del proyecto:

```bash
docker build -t zot-registry:5000/api-rust:v2 "$P3/rust-api"
docker push zot-registry:5000/api-rust:v2

docker build -t zot-registry:5000/go-dep1:v2 \
  -f "$P3/go-deployment-1/Dockerfile" "$P3"
docker push zot-registry:5000/go-dep1:v2

docker build -t zot-registry:5000/go-dep2:v2 \
  -f "$P3/go-deployment-2/Dockerfile" "$P3"
docker push zot-registry:5000/go-dep2:v2

docker build -t zot-registry:5000/go-consumer:v3 "$P3/go-consumer"
docker push zot-registry:5000/go-consumer:v3

docker build -t zot-registry:5000/mumn-operator:v8 \
  -f "$P3/mumn-operator/Dockerfile" "$P3/mumn-operator"
docker push zot-registry:5000/mumn-operator:v8
```

Verificar las imágenes publicadas:

```bash
curl -ksS -u admin:admin123 \
  https://localhost:5000/v2/_catalog
```

## 6. Instalar Gateway API, Envoy Gateway y Metrics Server

```bash
helm repo add envoy-gateway https://gateway.envoyproxy.io/helm
helm repo update

helm install eg envoy-gateway/gateway-helm \
  --version v1.3.0 \
  --namespace envoy-gateway-system \
  --create-namespace \
  --wait

kubectl wait --for=condition=Available \
  deployment/envoy-gateway \
  -n envoy-gateway-system \
  --timeout=180s
```

Metrics Server es necesario para que el HPA pueda leer CPU en Kind:

```bash
kubectl apply -f \
  https://github.com/kubernetes-sigs/metrics-server/releases/latest/download/components.yaml

kubectl patch deployment metrics-server -n kube-system --type=json \
  -p='[{"op":"add","path":"/spec/template/spec/containers/0/args/-","value":"--kubelet-insecure-tls"}]'

kubectl rollout status deployment/metrics-server \
  -n kube-system --timeout=180s
kubectl top nodes
```

## 7. Instalar el Operator SDK Helm-based

```bash
kubectl apply -f "$P3/k8s/namespace.yaml"

cd "$P3/mumn-operator"
make install
kubectl create namespace mumn-operator-system \
  --dry-run=client -o yaml | kubectl apply -f -

kubectl create secret docker-registry zot-auth \
  --docker-server=zot-registry:5000 \
  --docker-username=admin \
  --docker-password=admin123 \
  -n mumn-operator-system \
  --dry-run=client -o yaml | kubectl apply -f -

make deploy IMG=zot-registry:5000/mumn-operator:v8
kubectl rollout status deployment/mumn-operator-controller-manager \
  -n mumn-operator-system --timeout=180s
cd "$P3"
```

## 8. Crear secretos y desplegar la aplicación

El Operator y los Deployments necesitan autenticarse contra Zot:

```bash
kubectl create secret docker-registry zot-auth \
  --docker-server=zot-registry:5000 \
  --docker-username=admin \
  --docker-password=admin123 \
  -n mumn-k8s \
  --dry-run=client -o yaml | kubectl apply -f -
```

Aplicar componentes base, Gateway y CRs:

```bash
kubectl apply -f "$P3/k8s/rabbitmq/rabbitmq.yaml"
kubectl apply -f "$P3/k8s/deployments/valkey-instance.yaml"
kubectl apply -f "$P3/k8s/deployments/grafana-instance.yaml"
kubectl apply -f "$P3/k8s/gateway/gateway-class.yaml"
kubectl apply -f "$P3/k8s/gateway/gateway-routes.yaml"

kubectl apply -f "$P3/k8s/deployments/rust-api.yaml"
kubectl apply -f "$P3/k8s/deployments/go-deployment-1.yaml"
kubectl apply -f "$P3/k8s/deployments/go-deployment-2.yaml"
kubectl apply -f "$P3/k8s/deployments/go-consumer.yaml"
kubectl apply -f "$P3/k8s/deployments/api-rust-hpa.yaml"
```

Esperar los componentes:

```bash
kubectl wait --for=condition=Available deployment/api-rust \
  -n mumn-k8s --timeout=180s
kubectl wait --for=condition=Available deployment/go-deployment-1 \
  -n mumn-k8s --timeout=180s
kubectl wait --for=condition=Available deployment/go-deployment-2 \
  -n mumn-k8s --timeout=180s
kubectl wait --for=condition=Available deployment/go-consumer \
  -n mumn-k8s --timeout=180s
kubectl get pods -n mumn-k8s
```

## 9. Instalar Falco

```bash
helm repo add falcosecurity https://falcosecurity.github.io/charts
helm repo update

helm upgrade --install falco falcosecurity/falco \
  --namespace falco \
  --create-namespace \
  --values "$P3/k8s/falco/values.yaml" \
  --wait --timeout 5m

kubectl rollout status daemonset/falco -n falco --timeout=180s
kubectl get pods -n falco
```

## 10. Validar el flujo completo

Abrir una terminal para la API:

```bash
kubectl port-forward -n mumn-k8s svc/api-rust-svc 8080:8080
```

En otra terminal:

```bash
curl -fsS http://localhost:8080/health
curl -fsS -X POST http://localhost:8080/grpc-202500177 \
  -H 'Content-Type: application/json' \
  -d '{"country":"ESP","warplanes_in_air":42,"warships_in_water":14,"timestamp":"2026-01-01T00:00:00Z"}'
```

La respuesta debe indicar que el reporte fue enviado al cliente Go.

Validar RabbitMQ, Consumer y Valkey:

```bash
kubectl logs -n mumn-k8s deploy/go-deployment-1 --tail=20
kubectl logs -n mumn-k8s deploy/go-deployment-2 --tail=20
kubectl logs -n mumn-k8s deploy/go-consumer --tail=20

VALKEY_POD=$(kubectl get pod -n mumn-k8s \
  -l app=valkey-db-valkey -o jsonpath='{.items[0].metadata.name}')
kubectl exec -n mumn-k8s "$VALKEY_POD" -- valkey-cli DBSIZE
kubectl exec -n mumn-k8s "$VALKEY_POD" -- \
  valkey-cli ZREVRANGE top_warplanes_country 0 4 WITHSCORES
```

## 11. Validar Gateway API

```bash
kubectl get gatewayclass
kubectl get gateway,httproute -n mumn-k8s
kubectl describe gateway mumn-gateway -n mumn-k8s
```

Para probar la ruta a través de Envoy, obtener el Service generado:

```bash
GW_SVC=$(kubectl get svc -n envoy-gateway-system \
  -l gateway.envoyproxy.io/owning-gateway-name=mumn-gateway \
  -o jsonpath='{.items[0].metadata.name}')
kubectl port-forward -n envoy-gateway-system "svc/$GW_SVC" 8081:80
```

En otra terminal:

```bash
curl -fsS -X POST http://localhost:8081/grpc-202500177 \
  -H 'Content-Type: application/json' \
  -d '{"country":"ESP","warplanes_in_air":20,"warships_in_water":10,"timestamp":"2026-01-01T00:00:00Z"}'
```

## 12. Ejecutar Locust y comprobar HPA

Desde `proyecto3/`:

```bash
cd "$P3"
./venv-locust/bin/locust -f locustfile.py \
  --headless \
  --host http://127.0.0.1:8080 \
  -u 50 -r 10 \
  --run-time 60s \
  --only-summary
```

Durante la prueba, en otra terminal:

```bash
watch -n 5 'kubectl get hpa,deployments,pods -n mumn-k8s'
```

Resultado esperado:

- Locust completa solicitudes a `/grpc-202500177`.
- Las solicitudes fallidas son `0`.
- El HPA aumenta `api-rust` desde 1 hasta un máximo de 3 réplicas.
- `kubectl top pods -n mumn-k8s` muestra métricas de CPU.

## 13. Validar Grafana

```bash
kubectl port-forward -n mumn-k8s svc/grafana-server-svc 3001:3000
```

Abrir `http://localhost:3001` con:

```text
Usuario: admin
Contraseña: admin123
```

El dashboard debe contener:

- Máximo, mínimo y moda de aviones.
- Máximo, mínimo y moda de barcos.
- Top 5 países de aviones y barcos.
- Total y últimos reportes de ESP.
- Pie Chart de aviones por país.
- Pie Chart de barcos por país.

Los cinco países de prueba son:

```text
ESP, USA, RUS, CHN, GTM
```

## 14. Validar Falco

Ejecutar una lectura controlada:

```bash
API_POD=$(kubectl get pod -n mumn-k8s \
  -l app=api-rust -o jsonpath='{.items[0].metadata.name}')
API_NODE=$(kubectl get pod -n mumn-k8s "$API_POD" \
  -o jsonpath='{.spec.nodeName}')
FALCO_POD=$(kubectl get pod -n falco \
  -o jsonpath="{.items[?(@.spec.nodeName=='$API_NODE')].metadata.name}")

kubectl exec -n mumn-k8s "$API_POD" -- \
  cat /app/secretos/codigos_nucleares.txt

sleep 3
kubectl logs -n falco "$FALCO_POD" -c falco --since=1m \
  | grep "MUMN Sensitive Nuclear Codes Read"
```

La alerta debe identificar el archivo, comando, Pod, namespace e imagen.

## 15. Lista final para la demostración

```bash
kubectl get nodes -o wide
kubectl get gateway,httproute -n mumn-k8s
kubectl get hpa,deployments -n mumn-k8s
kubectl get crd | grep mumn.usac.edu.gt
kubectl get valkeyinstances,grafanainstances -n mumn-k8s
kubectl get pods -n mumn-k8s
kubectl get pods -n falco
curl -ksS -u admin:admin123 https://localhost:5000/v2/_catalog
```

Durante la evaluación se deben mostrar cuatro evidencias: catálogo de Zot,
tráfico de Locust, dashboard de Grafana y alerta de Falco.

## 16. Opcional: Dapr

La ruta `/dapr-202500177` es un punto extra de la guía, no un requisito
obligatorio del flujo principal. Puede validarse con el mismo formato JSON:

```bash
curl -fsS -X POST http://localhost:8080/dapr-202500177 \
  -H 'Content-Type: application/json' \
  -d '{"country":"ESP","warplanes_in_air":12,"warships_in_water":4,"timestamp":"2026-01-01T00:00:00Z"}'
```
