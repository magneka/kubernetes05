---
name: build-and-push
description: 'Build the Go products-api Docker image and push it to Docker Hub (magneka account). Use when: deploying, building, pushing, releasing the application image.'
argument-hint: 'Optional: image tag (default: latest)'
---

# Build and Push

Build the Go application inside Docker (multi-stage build) and push the image to Docker Hub at `magneka/products-api`.

## When to Use

- After making changes to the Go application code
- Before deploying to Kubernetes
- When asked to build, push, release, or deploy the app image

## Procedure

1. **Build the Docker image** from the `app/` subfolder using the multi-stage Dockerfile (no local Go installation needed):
   ```bash
   docker build -t magneka/products-api:latest ./app
   ```
   If a specific tag was requested, also tag with that version:
   ```bash
   docker build -t magneka/products-api:<tag> ./app
   ```

2. **Push the image** to Docker Hub:
   ```bash
   docker push magneka/products-api:latest
   ```
   If a specific tag was used:
   ```bash
   docker push magneka/products-api:<tag>
   ```

3. **Verify** the push succeeded by confirming the digest in the output.

4. **Report** the image name, tag, and digest to the user.

## Notes

- The Dockerfile uses a two-stage build: `golang:1.22-alpine` for compilation, `alpine:3.19` for the runtime image.
- `go mod tidy` runs inside the container — no Go needed on the host machine.
- The build context is the `app/` directory relative to the workspace root.
