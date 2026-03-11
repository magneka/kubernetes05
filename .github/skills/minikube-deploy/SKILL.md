---
name: minikube-deploy
description: 'Deploy or redeploy the products-api and MySQL to Minikube. Use when: deploying, redeploying, applying manifests, rolling out, updating Kubernetes, starting the app on minikube.'
argument-hint: 'Optional: "restart" to force restart all pods'
---

# Minikube Deploy

Deploy or redeploy the full stack (MySQL + products-api) to Minikube in the `go-products-app` namespace.

## When to Use

- First-time deployment to Minikube
- Redeploying after manifest changes
- Rolling out a new image version
- When asked to deploy, redeploy, start, or apply to Minikube

## Prerequisites

- Minikube running (`minikube status` should show Running)
- `kubectl` configured for Minikube
- Docker installed (for building and pushing the image)

## Procedure

1. **Build and push the Docker image** by following the [build-and-push](../build-and-push/SKILL.md) skill procedure.

2. **Ensure Minikube is running**:
   ```bash
   minikube status
   ```
   If not running, start it:
   ```bash
   minikube start
   ```

3. **Apply all manifests in order** (namespace first, then MySQL, then app):
   ```bash
   kubectl apply -f k8s/namespace.yaml
   kubectl apply -f k8s/mysql-secret.yaml -f k8s/mysql-pvc.yaml -f k8s/mysql-deployment.yaml -f k8s/mysql-service.yaml
   kubectl apply -f k8s/app-deployment.yaml -f k8s/app-service.yaml -f k8s/app-hpa.yaml
   ```

4. **Enable metrics-server** (required for HPA autoscaling):
   ```bash
   minikube addons enable metrics-server
   ```

5. **If redeploying** (resources already exist), restart deployments to pull fresh images:
   ```bash
   kubectl rollout restart deployment/mysql -n go-products-app
   kubectl rollout restart deployment/products-api -n go-products-app
   ```

6. **Wait for rollouts to finish**:
   ```bash
   kubectl rollout status deployment/mysql -n go-products-app --timeout=120s
   kubectl rollout status deployment/products-api -n go-products-app --timeout=120s
   ```

7. **Verify all pods are running**:
   ```bash
   kubectl get pods -n go-products-app
   ```
   All pods should show `1/1 Running`.

8. **Expose the service** and report the URL:
   ```bash
   minikube service products-api -n go-products-app --url
   ```
   Keep this terminal open for the tunnel to stay active.

9. **Verify health**:
   ```bash
   curl -s <URL>/health
   ```
   Should return `{"status":"ok"}`.

10. **Verify HPA**:
    ```bash
    kubectl get hpa -n go-products-app
    ```
    Should show min 3, max 6 replicas with CPU target of 70%.

11. **Report** the service URL, pod status, and HPA status to the user.
