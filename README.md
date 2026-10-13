# Personal Expense Tracker — Full Stack Project

This repository contains a full-stack Personal Expense Tracking application with an Angular frontend and a Go backend. The project is split into two main folders: `Client/PersonalExpenseTracking` (Angular) and `Server` (Go). The app supports user authentication, budgets, categories, expenses, and a WebSocket-based realtime feed.

## Table of Contents
- Project Overview
- Architecture & Structure
- Getting Started
  - Frontend (Angular)
  - Backend (Go)
- API Overview
- WebSocket
- Tests
- Development Notes
- Contributing
- License

## Project Overview
This application is a Personal Expense Tracker built to help individual users manage, visualize, and control their personal finances.

Goals
- Enable fast entry and classification of expenses so users can track spending habits daily.
- Provide budgeting tools that let users plan month-by-month spending and monitor adherence to targets.
- Offer clear dashboards and reports that surface trends (by category, time range, or budget) and actionable insights.
- Support realtime updates across multiple clients (e.g., mobile browser and desktop) via WebSocket so dashboards stay current.

Key Features
- Authentication & Authorization: user signup, login, password/session management, and JWT-based API security.
- Budgets: create, edit, and track budgets (monthly or custom ranges) with aggregated spending vs. allocation.
- Categories: add/organize spending categories (e.g., Groceries, Rent, Transport) and attach icons/metadata.
- Expenses: quick creation of expense records with amount, date, category, notes, and optional receipt/image.
- Dashboard & Reports: visualize spending over time, category breakdowns, and budget progress.
- Realtime Sync: WebSocket endpoint to broadcast new expenses and updates to connected clients in realtime.

Typical User Flows
- Onboarding: user signs up, optionally creates primary budgets and categories, and links a primary account (if supported).
- Logging Expenses: user records an expense from a quick-entry form; the frontend posts to `/api/expense` and receives an update broadcast.
- Reviewing Budgets: user opens a dashboard, inspects budget progress, drills into expenses in a category, and adjusts allocations.

Tech Stack Summary
- Frontend: Angular SPA (code under `Client/PersonalExpenseTracking/src/app`) using standard Angular services for API calls and state management.
- Backend: Go (modules under `Server/Internal`) exposing REST endpoints and a WebSocket hub for realtime features.
- Persistence: the server uses a repository pattern (`Server/Internal/Repo`) — check `db.go` for the specific DB driver configuration.
- Auth: JWT and optional OIDC support under `Server/Internal/Auth`.

Data Model & Storage (high level)
- User: profile, authentication credentials, preferences.
- Budget: owner, name, period (start/end), allocations per category.
- Category: owner-scoped name, type, optional icon.
- Expense: amount, currency, timestamp, category reference, optional metadata (notes, receipt URL).

Security & Privacy
- Authentication uses short-lived JWTs plus refresh patterns (see `Internal/Auth`).
- Sensitive secrets (DB credentials, JWT secret) are expected to be provided via environment variables or a secure configuration store (see `Internal/Config/config.go`).
- The app is designed for single-user privacy per account; production deployments should enable TLS and secure storage for uploaded receipts.

Scalability & Extensibility
- The backend follows a repository/service pattern to make it straightforward to swap persistent stores or add caching layers.
- WebSocket hub is centralized; for horizontal scaling, consider a message broker (Redis/NSQ) for cross-instance broadcasts.
- Integrations: planned extensions might include CSV import/export, bank-sync via Plaid (or equivalent), recurring transactions, and mobile clients.

Limitations & Next Improvements
- Current codebase focuses on core features; integrations and payment imports are not implemented out-of-the-box.
- For multi-tenant or shared family budgeting, data model and permissioning will need extension.

This description should help contributors and maintainers quickly understand the product vision and the main responsibilities of the code modules in this repo.

## Architecture & Structure

Top-level layout:

- `Client/PersonalExpenseTracking` — Angular frontend (source under `src/`)
  - Key files: `angular.json`, `package.json`, `src/main.ts`, `src/index.html`
  - App modules and components under `src/app/` (e.g., `dashboard`, `budget`, `login`, `signup`, `new-expense`)

- `Server` — Go backend
  - `cmd/main.go` — application entrypoint
  - `Internal/` — core server code organized by responsibility
    - `Actions/` — action-level logic for `Budget`, `Category`, `Expense`, `User`
    - `Auth/` — JWT, OIDC, claims, middleware and session handling
    - `Config/` — configuration loader (`config.go`)
    - `db/` — database connection and helpers (`db.go`)
    - `Handler/` — HTTP handlers for auth, budget, category, expense, user
    - `Model/` — domain models (Budget, Category, Expense, User, Session)
    - `Repo/` — repository layer and some mocks for testing
    - `Route/` — route registration (e.g., `Budget.route.go`, `auth.route.go`)
    - `Services/` — business logic services
    - `WebSocket/` — websocket hub, client, and handlers
  - `utils/crypt.go` — encryption utilities

## Getting Started

Prerequisites:
- Node.js and npm (for Angular)
- Angular CLI (optional but recommended)
- Go (1.18+ recommended)
- A running database if the server expects one (check `Internal/Config/config.go` and `Internal/db/db.go` for details)

Frontend (Angular)

1. Open a terminal and change into the frontend folder:

```
cd Client/PersonalExpenseTracking
```

2. Install dependencies and run the dev server:

```
npm install
npm start
# or with Angular CLI
ng serve
```

3. The frontend dev server typically runs at `http://localhost:4200`.

Backend (Go)

1. Change into the server folder and build or run the server:

```
cd Server
go mod tidy
go run ./cmd
```

2. Check configuration in `Internal/Config/config.go` and environment variables used in `Internal/db/db.go` for database connection strings, JWT secrets, and other runtime settings.

3. The server typically exposes REST endpoints under `/api/...` and a WebSocket endpoint (see WebSocket section).

## API Overview

The server organizes routes under `Internal/Route`. Main API groups include:

- Authentication: `/api/auth/*` — login/signup/token refresh
- Users: `/api/user/*` — user profile and management
- Budgets: `/api/budget/*` — create/list/update budgets
- Categories: `/api/category/*` — CRUD for categories
- Expenses: `/api/expense/*` — create/list/update expenses

Browse the Go route files in `Server/Internal/Route` (e.g., `User.route.go`, `Budget.route.go`) to see exact endpoints and handlers.

## WebSocket

Realtime features are implemented in `Server/Internal/WebSocket`. The code includes a hub that manages clients, broadcast messaging, and route-level handlers for upgrading HTTP connections to WebSocket connections. Look at `WebSocket/router.go` and `ws_handler.go` for details and the expected message format.

## Tests

Server tests:
- Unit and integration tests live under `Server/Internal/Handler` and `Server/Internal/test` (files like `Budget_handler_test.go`, `route_Test.go`, `Budget_test.go`). Run them with:

```
cd Server
go test ./...
```

Frontend tests:
- Angular component/spec tests are alongside components (e.g., `app.component.spec.ts`, `budget.component.spec.ts`). Run with:

```
cd Client/PersonalExpenseTracking
npm test
```

## Development Notes

- The backend uses a repository pattern with mock repositories present for unit testing (see `Internal/Repo/mock_*.go`).
- Authentication uses JWT and OIDC utilities under `Internal/Auth`.
- Database connection and migrations (if any) are handled under `Internal/db` — inspect `db.go` for provider-specific logic.

## Contributing

1. Fork the repo and create a feature branch.
2. Follow existing code conventions for Go (gofmt/golangci-lint) and Angular style.
3. Add tests for new features and run the test suites.
4. Open a pull request describing the changes.

## License
This repository does not include a license file. Add a `LICENSE` file in the project root to clarify terms.

## Where to Look Next

- Frontend entry and components: `Client/PersonalExpenseTracking/src/app`
- Backend routes and handlers: `Server/Internal/Route` and `Server/Internal/Handler`
- Auth and security: `Server/Internal/Auth`
- Websocket core: `Server/Internal/WebSocket`

If you want, I can:
- add more detailed API docs with concrete route examples and request/response samples, or
- wire up a local docker-compose database and add setup instructions.

---
Generated: README for the Personal Expense Tracker project.
