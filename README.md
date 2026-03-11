# Products API on Kubernetes

A REST API for managing products, built with Go and backed by MySQL, deployed on Kubernetes (Minikube).

## Architecture

```
┌──────────────────────────────────────────────────────┐
│                  Kubernetes (Minikube)                │
│                  Namespace: go-products-app           │
│                                                      │
│  ┌──────────────────┐      ┌──────────────────────┐  │
│  │  products-api    │      │  mysql                │  │
│  │  (Go REST API)   │─────▶│  (MySQL 8.0)         │  │
│  │  Port: 8080      │      │  Port: 3306           │  │
│  │  NodePort: 30080 │      │  PVC: 1Gi             │  │
│  └──────────────────┘      └──────────────────────┘  │
│         ▲                                            │
└─────────┼────────────────────────────────────────────┘
          │
     minikube service
```

## Project Structure

```
kubernetes05/
├── README.md
├── test-api.http              # REST Client test file
├── app/
│   ├── main.go                # Go REST API (all handlers)
│   ├── go.mod                 # Go module definition
│   └── Dockerfile             # Multi-stage Docker build
└── k8s/
    ├── namespace.yaml         # go-products-app namespace
    ├── mysql-secret.yaml      # Database credentials
    ├── mysql-pvc.yaml         # Persistent storage (1Gi)
    ├── mysql-deployment.yaml  # MySQL 8.0 deployment
    ├── mysql-service.yaml     # MySQL ClusterIP service
    ├── app-deployment.yaml    # Go API deployment
    └── app-service.yaml       # Go API NodePort service
```

## Prerequisites

- [Docker](https://docs.docker.com/get-docker/)
- [Minikube](https://minikube.sigs.k8s.io/docs/start/)
- [kubectl](https://kubernetes.io/docs/tasks/tools/)

No Go installation required — the application is built entirely inside Docker.

## Product Model

| Field       | Type    | Description              |
|-------------|---------|--------------------------|
| id          | uint    | Auto-increment primary key |
| name        | string  | Product name (required)  |
| description | string  | Product description      |
| price       | float64 | Product price (required) |
| quantity    | int     | Stock quantity (required)|

## API Endpoints

| Method | Path             | Description         |
|--------|------------------|---------------------|
| GET    | /health          | Health check         |
| GET    | /products        | List all products    |
| GET    | /products/:id    | Get product by ID    |
| POST   | /products        | Create a product     |
| PUT    | /products/:id    | Update a product     |
| DELETE | /products/:id    | Delete a product     |
| GET    | /products/count  | Get total count      |

## Build & Deploy

### 1. Start Minikube

```bash
minikube start
```

### 2. Build and Push Docker Image

```bash
docker build -t magneka/products-api:latest ./app
docker push magneka/products-api:latest
```

### 3. Deploy to Kubernetes

```bash
# Create namespace first
kubectl apply -f k8s/namespace.yaml

# Deploy MySQL (secret, storage, deployment, service)
kubectl apply -f k8s/mysql-secret.yaml \
              -f k8s/mysql-pvc.yaml \
              -f k8s/mysql-deployment.yaml \
              -f k8s/mysql-service.yaml

# Deploy the API
kubectl apply -f k8s/app-deployment.yaml \
              -f k8s/app-service.yaml
```

### 4. Verify Pods Are Running

```bash
kubectl get pods -n go-products-app
```

Expected output:

```
NAME                            READY   STATUS    RESTARTS   AGE
mysql-xxxxxxxxx-xxxxx           1/1     Running   0          1m
products-api-xxxxxxxxx-xxxxx    1/1     Running   0          1m
```

### 5. Access the API

```bash
minikube service products-api -n go-products-app --url
```

This outputs a URL like `http://127.0.0.1:55825`. Keep the terminal open — the tunnel stays active while it runs.

## Testing the API

### Using the HTTP Test File

Open `test-api.http` in VS Code with the [REST Client](https://marketplace.visualstudio.com/items?itemName=humao.rest-client) extension. Update the `@baseUrl` variable with your Minikube URL, then click "Send Request" above each request.

### Using curl

Replace `$URL` with the URL from `minikube service`:

```bash
# Health check
curl $URL/health

# Create a product
curl -X POST $URL/products \
  -H "Content-Type: application/json" \
  -d '{"name":"Laptop","description":"High-performance laptop","price":1299.99,"quantity":50}'

# List all products
curl $URL/products

# Get product by ID
curl $URL/products/1

# Update a product
curl -X PUT $URL/products/1 \
  -H "Content-Type: application/json" \
  -d '{"name":"Laptop Pro","description":"Upgraded laptop","price":1599.99,"quantity":30}'

# Get product count
curl $URL/products/count

# Delete a product
curl -X DELETE $URL/products/1
```

## Database Credentials

Stored in `k8s/mysql-secret.yaml` (base64 encoded):

| Key                  | Value         |
|----------------------|---------------|
| MYSQL_ROOT_PASSWORD  | rootpassword  |
| MYSQL_DATABASE       | productsdb    |
| MYSQL_USER           | productsuser  |
| MYSQL_PASSWORD       | productspass  |

> **Note:** For production, use stronger passwords and consider a secrets manager.

## Cleanup

```bash
# Delete all resources in the namespace
kubectl delete namespace go-products-app

# Stop Minikube
minikube stop
```
