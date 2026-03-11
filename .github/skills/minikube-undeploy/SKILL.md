---
name: minikube-undeploy
description: 'Remove all products-api and MySQL resources from Minikube. Use when: undeploying, tearing down, cleaning up, removing, deleting the app from Kubernetes/minikube.'
---

# Minikube Undeploy

Remove the entire go-products-app stack from Minikube by deleting the namespace (which cascades to all resources within it).

## When to Use

- Tearing down the deployment
- Cleaning up after testing
- When asked to undeploy, remove, delete, tear down, or clean up Minikube resources

## Procedure

1. **Delete the namespace** (this removes all resources — deployments, services, secrets, PVCs):
   ```bash
   kubectl delete namespace go-products-app
   ```

2. **Verify the namespace is gone**:
   ```bash
   kubectl get namespace go-products-app
   ```
   Should return `Error from server (NotFound)`.

3. **Report** that all resources have been removed.

## Notes

- Deleting the namespace removes everything: deployments, services, secrets, PVCs, and pods.
- The Docker image on Docker Hub (`magneka/products-api`) is NOT removed.
- The PersistentVolume data will be lost.
- To redeploy after undeploying, use the `/minikube-deploy` skill.
