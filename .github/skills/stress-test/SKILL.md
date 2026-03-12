---
name: stress-test
description: 'Stress test the products-api REST endpoints using wrk. Use when: load testing, benchmarking, performance testing, stress testing the API.'
argument-hint: 'Optional: specific resource to test (e.g., products, customers, users) or "all" for all endpoints'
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

   ### Products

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

   **Create products (POST):**
   ```bash
   wrk -t4 -c50 -d15s -s .github/skills/stress-test/resources/post.lua <URL>/products
   ```

   ### Customers

   **List customers:**
   ```bash
   wrk -t4 -c50 -d15s <URL>/customers
   ```

   **Get single customer:**
   ```bash
   wrk -t4 -c50 -d15s <URL>/customers/1
   ```

   **Customer count:**
   ```bash
   wrk -t4 -c50 -d15s <URL>/customers/count
   ```

   **Create customers (POST):**
   ```bash
   wrk -t4 -c50 -d15s -s .github/skills/stress-test/resources/post-customer.lua <URL>/customers
   ```

   ### Users

   **List users:**
   ```bash
   wrk -t4 -c50 -d15s <URL>/users
   ```

   **Get single user:**
   ```bash
   wrk -t4 -c50 -d15s <URL>/users/1
   ```

   **User count:**
   ```bash
   wrk -t4 -c50 -d15s <URL>/users/count
   ```

   **Create users (POST):**
   ```bash
   wrk -t4 -c50 -d15s -s .github/skills/stress-test/resources/post-user.lua <URL>/users
   ```

4. **Report results** in a table:

   | Endpoint | Req/sec | Avg Latency | Max Latency | Errors |
   |----------|---------|-------------|-------------|--------|
   | GET /health | ... | ... | ... | ... |
   | GET /products | ... | ... | ... | ... |
   | GET /products/1 | ... | ... | ... | ... |
   | GET /products/count | ... | ... | ... | ... |
   | POST /products | ... | ... | ... | ... |
   | GET /customers | ... | ... | ... | ... |
   | GET /customers/1 | ... | ... | ... | ... |
   | GET /customers/count | ... | ... | ... | ... |
   | POST /customers | ... | ... | ... | ... |
   | GET /users | ... | ... | ... | ... |
   | GET /users/1 | ... | ... | ... | ... |
   | GET /users/count | ... | ... | ... | ... |
   | POST /users | ... | ... | ... | ... |

## Notes

- Lua scripts in `.github/skills/stress-test/resources/`:
  - `post.lua` — generates product bodies (name, description, price, quantity)
  - `post-customer.lua` — generates customer bodies (name, email, phone, address)
  - `post-user.lua` — generates user bodies (name, email, password_hash, enabled, retries)
- If a specific resource is requested (e.g., "products"), only test that resource's endpoints.
- If "all" or no argument is given, test all endpoints.
- Always print `echo "=== <ENDPOINT> ==="` before each test for readability.
