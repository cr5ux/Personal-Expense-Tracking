"""
Project Analysis — Personal Expense Tracking

This document summarises the current workspace layout, responsibilities of the Client and Server components, key files to inspect, and short next steps to get the app running and hardened.

---

## Overview

- Architecture: Angular frontend + Go backend (Gin + sqlx + JWT + Gorilla WebSocket).
- Purpose: let authenticated users create budgets, record expenses, and view aggregated reports (daily/monthly/yearly) by category.

---

## Workspace (high level)

```
two/
├── Client/PersonalExpenseTracking/   # Angular SPA
│   ├── angular.json, package.json
│   └── src/
│       ├── main.ts, index.html, styles.css
│       └── app/                      # Angular components & routes
├── Server/                           # Go API server
│   ├── cmd/main.go                   # server entrypoint
│   ├── go.mod
│   └── Internal/
│       ├── Auth/       # JWT, middleware, session
│       ├── Handler/    # HTTP handlers (Gin)
│       ├── Repo/       # DB repo + mocks
│       ├── Model/      # domain models
│       ├── Services/   # business logic / reports
│       ├── WebSocket/  # ws hub & clients
│       └── db/         # DB connection adapter
└── project_analysis.md               # (this file)
```

---

## Key areas and files to review

- Backend
  - `cmd/main.go` — application bootstrap and route registration
  - `Internal/Handler/` — Gin handlers that expose `/api/*` endpoints
  - `Internal/Repo/` — repository implementations and `mock_*` test doubles
  - `Internal/Services/Expense.service.go` — aggregation/reporting logic
  - `Internal/Auth/` — JWT creation/validation and cookie middleware
  - `Internal/WebSocket/` — hub and client realtime code
-
## Detailed Backend Description

The backend is a Gin-based REST API with layered responsibility separation: routing/handlers, services (business logic), repositories (DB access), auth, and realtime.

- Entrypoint & startup: [Server/cmd/main.go](Server/cmd/main.go) initializes the DB connection (`Internal/db/db.go`), loads config/OIDC, registers routes, and starts Gin on `:8080`.

- Routing & handlers: handlers live in [Server/Internal/Handler/](Server/Internal/Handler/). Handlers are lightweight: they
  - validate authentication via middleware, parse request inputs, call repository or service methods, and write JSON responses;
  - example: [Server/Internal/Handler/Expense.handler.go](Server/Internal/Handler/Expense.handler.go) implements `GetAllExpenses`, `GetByID`, `GetByDate`, `GetByCategory`, `GetByAmount`, `GetReport`, `CreateExpense`, and `UpdateExpense`.

- Service layer (business rules): [Server/Internal/Services/](Server/Internal/Services/) contains logic that composes repo calls and computes derived results.
  - `Expense.service.go` implements `GetReport(ctx, userID)` which:
    - loads all categories, queries expenses per category, parses timestamps, and computes maps of totals per category for the current day, month, and year;
    - returns a `Model.ExpenseReport` with `TotalDay`, `TotalMonth`, `TotalYear`, and a timestamp.

- Repository layer (DB access): [Server/Internal/Repo/](Server/Internal/Repo/) uses `github.com/jmoiron/sqlx` to run parameterized SQL queries.
  - `Expense.Repo.go` exposes methods like `GetAllExpenses`, `GetExpenseByID`, `GetExpenseByDate`, `GetExpenseByCategory`, `GetExpenseByAmount`, `CreateExpense`, and `UpdateExpense`.
  - Note: current SQL uses quoted identifiers like `"Expense _ User"` (contains a space) — this should be standardized (snake_case) to avoid runtime surprises.

- Authentication & middleware: [Server/Internal/Auth/](Server/Internal/Auth/) implements JWT creation/validation and Gin middleware:
  - `JWT.go` provides `CreateAccessToken`, `CreateRefreshToken`, `ValidateAccessToken`, and `ValidateRefreshToken` (currently using hardcoded keys `secretKey` / `refreshKey` — move to env vars for production).
  - `middleware.go` reads the `accessToken` cookie, validates it, and sets `userID` in the Gin context for handlers to use.

- Database connection: [Server/Internal/db/db.go](Server/Internal/db/db.go) opens a `sqlx` connection to Postgres using a connection URL and configures the connection pool (`SetMaxOpenConns`, `SetMaxIdleConns`, `SetConnMaxLifetime`).

- Realtime: [Server/Internal/WebSocket/hub.go](Server/Internal/WebSocket/hub.go) implements a Hub with `register`, `unregister`, and `broadcast` channels; connected `Client` instances read/write messages via `send` channels. Handlers may use SSE (`GetReport`) or the WebSocket hub to push updates.

- Error handling & patterns:
  - Handlers propagate repository/service errors to HTTP 500 responses; input validation returns 400. Logging is performed with `log` for startup and runtime errors.
  - Repos use `SelectContext`/`GetContext` to bind results into model structs.

- Tests & mocks:
  - The repo package includes `mock_*.repo.go` test doubles (using `stretchr/testify/mock`) to allow service and handler tests without a live DB.

Recommendations (high priority):
  1. Move JWT secrets and DB connection strings to environment variables or a secrets store.
  2. Standardize DB schema identifiers (remove spaces, use snake_case) and add migrations (golang-migrate).
  3. Add route guards and tests that exercise auth middleware along with handler flows.
  4. Consider moving SSE/long-polling `GetReport` to a dedicated pub/sub or use the WebSocket hub consistently for streaming updates.

- Frontend
  - `Client/PersonalExpenseTracking/src/app/app.routes.ts` — route configuration
  - `Client/PersonalExpenseTracking/src/app/app.component.ts` — root component
  - `Client/PersonalExpenseTracking/package.json` — scripts and dependencies

---

## Quick description — responsibilities

- Server (Go):
  - Provide REST endpoints under `/api` for users, budgets, categories, expenses.
  - Authenticate using JWT via secure HttpOnly cookies and provide refresh flows.
  - Aggregate expense data (daily/monthly/yearly) in `Services` and expose `/api/expenses/report`.
  - Optionally broadcast changes to connected clients via the WebSocket hub.

- Client (Angular):
  - SPA UI for registration/login, creating budgets, adding expenses, and viewing reports.
  - Should call backend endpoints and manage auth cookies; route-guards needed for protected views.

---

## How to run (development)

- Backend (from `Server/`):
  - set environment variables (DB connection, JWT secrets) or use a local `.env` file
  - build and run: `go run ./cmd` (or `go build ./cmd && ./cmd`)

- Frontend (from `Client/PersonalExpenseTracking`):
  - install: `npm install`
  - run: `npm start` or `ng serve`

Note: ensure CORS and cookie domains are configured to allow the SPA to send/receive auth cookies.

---

## Short checklist / next steps

1. Add Angular HTTP services and route guards to call `/api` endpoints.
2. Standardize DB column names (remove accidental spaces, use snake_case).
3. Add migrations (e.g., golang-migrate) and move DB credentials into env vars.
4. Add end-to-end smoke tests to validate auth + expense flows.

---

If you want, I can now (a) create a minimal Angular service for `/api/auth/login`, (b) scaffold a simple `docker-compose` for Postgres, or (c) run unit tests in `Server/`. Which would you like next?
"""
