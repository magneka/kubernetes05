---
name: stress-test
description: 'Stress test the products-api REST endpoints using wrk. Use when: load testing, benchmarking, performance testing, stress testing the API.'
argument-hint: 'Optional: specific endpoint to test (e.g., /products, /health) or "all" for all endpoints'
---

# Stress Test

Run load tests against the products-api using `wrk` (4 threads, 50 connections, 15 seconds per endpoint).

## When to Use

- After deploying a new version to verify performance
- When comparing before/after performance of a change
- When asked to stress test, load test, benchmark, or performance test the API

## Prerequisites

- `wrk` installed (`brew install wrk` on macOS)
- The products-api running and accessible (via `minikube service products-api -n go-products-app --url`)

## Procedure

1. **Get the service URL** by running:
   ```bash
   minikube service products-api -n go-products-app --url
   ```
   Keep the terminal open — the tunnel must stay active. Store the URL (e.g., `http://127.0.0.1:XXXXX`).

2. **Verify the API is reachable**:
   ```bash
   curl -s <URL>/health
   ```

3. **Run stress tests** against each endpoint (4 threads, 50 connections, 15 seconds):

   **Health check:**
   ```bash
   wrk -t4 -c50 -d15s <URL>/health
   ```

   **List products:**
   ```bash
   wrk -t4 -c50 -d15s <URL>/products
   ```

   **Get single product:**
   ```bash
   wrk -t4 -c50 -d15s <URL>/products/1
   ```

   **Product count:**
   ```bash
   wrk -t4 -c50 -d15s <URL>/products/count
   ```

   **Create products (POST)** — use the Lua script at `.github/skills/stress-test/resources/post.lua`:
   ```bash
   wrk -t4 -c50 -d15s -s .github/skills/stress-test/resources/post.lua <URL>/products
   ```

4. **Report results** in a table:

   | Endpoint | Req/sec | Avg Latency | Max Latency | Errors |
   |----------|---------|-------------|-------------|--------|
   | GET /health | ... | ... | ... | ... |
   | GET /products | ... | ... | ... | ... |
   | GET /products/1 | ... | ... | ... | ... |
   | GET /products/count | ... | ... | ... | ... |
   | POST /products | ... | ... | ... | ... |

## Notes

- The `post.lua` script generates unique product names with random prices and quantities.
- If a specific endpoint is requested, only test that endpoint.
- If "all" or no argument is given, test all endpoints.
- Always print `echo "=== <ENDPOINT> ==="` before each test for readability.
