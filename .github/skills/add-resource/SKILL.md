---
name: add-resource
description: 'Scaffold a new REST resource (model, repo, handler) for the Go products-api. Use when: adding a new database table, new entity, new CRUD endpoints, new resource.'
argument-hint: 'Resource name and fields, e.g. "order with customer_id:int, total:float64, status:string"'
---

# Add Resource

Scaffold a new REST resource with full CRUD + count endpoints following the established layered architecture.

## When to Use

- Adding a new database table / entity to the API
- User asks for new endpoints like "add orders", "add categories", etc.
- Expanding the API with a new resource

## Architecture

The app uses a 3-layer pattern. Each new resource needs one file in each layer:

```
app/
├── model/{resource}.go      # Struct with JSON tags
├── repo/{resource}.go       # SQL queries (CREATE TABLE, CRUD, Count)
├── handler/{resource}.go    # HTTP handlers (routes, validation, calls repo)
└── main.go                  # Route registration + table creation
```

## Reference Files

Use these existing files as implementation templates:

- **Model**: `app/model/product.go` — struct with `uint` ID and `json` tags
- **Repo**: `app/repo/product.go` — `createXxxTable()` (unexported), `CountXxx()`, `ListXxx()`, `CreateXxx()`, `GetXxx()`, `UpdateXxx()`, `DeleteXxx()` (all exported)
- **Handler**: `app/handler/product.go` — `XxxCountHandler`, `XxxsHandler`, `XxxByIDHandler` (exported), plus unexported `listXxx`, `createXxx`, `getXxx`, `updateXxx`, `deleteXxx`
- **Response helpers**: `app/handler/response.go` — `respondJSON()`, `respondError()` (reuse, don't duplicate)
- **Shared types**: `app/model/response.go` — `CountResponse`, `ErrorResponse` (reuse, don't duplicate)
- **DB init**: `app/repo/db.go` — `Init()`, `Ping()`, `CreateTables()` (update to call new table creator)

## Procedure

1. **Ask the user** (if not provided): resource name and fields with types.

2. **Create `app/model/{resource}.go`**:
   - Package `model`
   - Struct with `ID uint` as first field, remaining fields from user input
   - All fields have `json:"snake_case"` tags

3. **Create `app/repo/{resource}.go`**:
   - Package `repo`, import `"database/sql"` and `"products-api/model"`
   - Unexported `create{Resource}sTable()` with `CREATE TABLE IF NOT EXISTS`
   - Use `INT AUTO_INCREMENT PRIMARY KEY` for id
   - Use parameterized queries (`?`) for all user values — never interpolate
   - Exported functions: `Count{Resource}s`, `List{Resource}s` (ORDER BY id DESC LIMIT 200), `Create{Resource}`, `Get{Resource}`, `Update{Resource}`, `Delete{Resource}`
   - `Get{Resource}` returns `(*model.X, error)` — return `nil, nil` for not found (`sql.ErrNoRows`)
   - `Update{Resource}` and `Delete{Resource}` return `(bool, error)` — bool is whether row was found
   - `Create{Resource}` takes pointer, sets ID from `LastInsertId`

4. **Create `app/handler/{resource}.go`**:
   - Package `handler`, import `"products-api/model"` and `"products-api/repo"`
   - Exported route handlers: `{Resource}CountHandler`, `{Resource}sHandler`, `{Resource}ByIDHandler`
   - `{Resource}ByIDHandler` parses ID from URL path `/{resources}/{id}`, skips `"count"` path
   - Unexported CRUD functions: `list{Resource}s`, `create{Resource}`, `get{Resource}`, `update{Resource}`, `delete{Resource}`
   - Validate required fields, return 400 with message
   - Use `respondJSON` and `respondError` from `handler/response.go`
   - Return 201 for create, 204 (no body) for delete, 200 for others

5. **Update `app/repo/db.go`**: Add call to `create{Resource}sTable()` inside `CreateTables()`.

6. **Update `app/main.go`**: Register 3 routes in the mux:
   ```go
   mux.HandleFunc("/{resources}/count", handler.{Resource}CountHandler)
   mux.HandleFunc("/{resources}/", handler.{Resource}ByIDHandler)
   mux.HandleFunc("/{resources}", handler.{Resource}sHandler)
   ```

7. **Update `test-api.http`**: Add test requests for the new resource (create 2-3, list, get by ID, update, count, delete, verify count).

8. **Build, push, and redeploy** using the `build-and-push` skill, then:
   ```bash
   kubectl rollout restart deployment/products-api -n go-products-app
   kubectl rollout status deployment/products-api -n go-products-app --timeout=60s
   ```

9. **Verify** with curl: test count, create, list, get, update, delete endpoints.

## Naming Conventions

| Item | Pattern | Example (resource: `order`) |
|---|---|---|
| Model file | `app/model/order.go` | `type Order struct` |
| Repo file | `app/repo/order.go` | `func CreateOrder(o *model.Order)` |
| Handler file | `app/handler/order.go` | `func OrdersHandler(...)` |
| DB table | `orders` | `CREATE TABLE IF NOT EXISTS orders` |
| Routes | `/orders`, `/orders/{id}`, `/orders/count` | — |
| Table creator | `createOrdersTable()` | unexported, called from `CreateTables()` |

## SQL Type Mapping

| Go type | MySQL type |
|---|---|
| `uint` | `INT AUTO_INCREMENT PRIMARY KEY` (ID only) |
| `int` | `INT` |
| `string` | `VARCHAR(255)` or `TEXT` for long fields |
| `float64` | `DECIMAL(10,2)` |
| `bool` | `BOOLEAN` |
| `time.Time` | `DATETIME` |

## Notes

- All SQL queries use `?` placeholders — never string interpolation
- List endpoints use `ORDER BY id DESC LIMIT 200` for performance
- The `db` variable in repo is package-level, initialized via `repo.Init(db)` in main
- No local Go needed — Docker multi-stage build handles compilation
