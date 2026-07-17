# Personal Expense Tracking Project Analysis

This document provides a comprehensive analysis of the **Personal Expense Tracking** project structure, architecture, data flow, database schemas, and codebase quality.

---

## 📸 Executive Summary

The project is a multi-tier **Personal Expense Tracking System** composed of:
1. **Server (Go)**: A clean-architecture REST API server leveraging the **Gin** HTTP framework, **sqlx** for database persistence (PostgreSQL connection pool), **JWT (JSON Web Tokens)** for secure, cookie-based session authentication, and raw **Gorilla WebSockets** for real-time state synchronization.
2. **Client (Angular)**: A modern frontend Single Page Application (SPA). Structurally organised with standalone components, but currently in a scaffolding / boilerplate phase.

---

## 📁 Repository Structure

```
two/
├── Client/
│   └── PersonalExpenseTracking/
│       ├── src/
│       │   ├── app/
│       │   │   ├── budget-form/          # Form component to create/edit budgets
│       │   │   ├── expense-form/         # Form component to record expenses
│       │   │   ├── expense-table/        # Component rendering the summary table
│       │   │   ├── login/                # Authentication page
│       │   │   ├── sign-up/              # Registration page
│       │   │   ├── app.routes.ts         # Navigation routes for Angular
│       │   │   └── app.component.ts      # Main root client view
│       │   ├── main.ts                   # Bootstraps Angular app
│       │   └── index.html
│       ├── package.json
│       └── tsconfig.json
└── Server/
    ├── cmd/
    │   └── main.go                       # Application entrypoint
    ├── Internal/
    │   ├── Model/                        # Domain entities representation
    │   ├── Repo/                         # DB Query interface & mock suites
    │   ├── Services/                     # Business analytics & reports logic
    │   ├── Actions/                      # Light orchestration wrapper/adapters
    │   ├── Handler/                      # Gin REST Controller HTTP layer
    │   ├── Route/                        # Group registration & endpoints mapping
    │   ├── Auth/                         # JWT signing/validation & Gin Cookie Middleware
    │   ├── WebSocket/                    # Goroutines based websocket clients & hub
    │   ├── db/                           # DB connection pool adapter
    │   └── test/                         # E2E Integrations tests
    ├── .env                              # Local server environment vars
    ├── go.mod
    └── go.sum
```

---

## ⚙️ Backend Architecture (Go)

The Go backend follows a variant of the **Separation of Concerns / Clean Layered Architecture**:

```mermaid
graph TD
    Client[HTTP Client / Frontend] -->|REST / Cookies| Routes[Route Layer]
    Routes -->|Auth Middleware| Handlers[Handler / Controller Layer]
    Handlers -->|Orchestrates| Actions[Action Layer]
    Handlers -->|Aggregate logic| Services[Service Layer]
    Actions -->|Queries| Repos[Repository Layer]
    Services -->|Queries| Repos
    Repos -->|sqlx| Database[(PostgreSQL)]
```

### 1. Database Layer (`db/` & [Repo/](file:///c:/Users/sarma/OneDrive/Desktop/GO/two/Server/Internal/Services/Expense.service.go#17-18))
- **DBMS Connection**: Managed inside [db/db.go](file:///c:/Users/sarma/OneDrive/Desktop/GO/two/Server/Internal/db/db.go). It connects to PostgreSQL via a connection-multiplexing string `postgres://postgres:Another@1234@localhost:5432/Personal_Expense_Tracking_DB?sslmode=disable`.
- **Connection Configuration**:
  - `SetMaxOpenConns(25)`
  - `SetMaxIdleConns(5)`
  - `SetConnMaxLifetime(5 * time.Minute)`
- **Repositories**: Standard interfaces are established with database interactions separated per model. All select/execute actions bind parameterized queries (`$1`, `$2`, etc.) to prevent SQL injections.
- **Testing Mocks**: Contains corresponding `mock_*.repo.go` structures utilizing `github.com/stretchr/testify/mock`, enabling offline repository testing without db connections.

### 2. Service Layer ([Services/](file:///c:/Users/sarma/OneDrive/Desktop/GO/two/Server/Internal/Services/Expense.service.go#11-15))
- Handles compound business logic.
- **Expense Aggregator**: [Services/Expense.service.go](file:///c:/Users/sarma/OneDrive/Desktop/GO/two/Server/Internal/Services/Expense.service.go) features a [GetReport(ctx, userID)](file:///c:/Users/sarma/OneDrive/Desktop/GO/two/Server/Internal/Services/Expense.service.go#17-18) algorithm that aggregates expense histories into **daily, monthly, and yearly totals** categorised by Category ID mappings.

### 3. JWT & Authentication Middleware ([Auth/](file:///c:/Users/sarma/OneDrive/Desktop/GO/two/Server/Internal/Handler/Budget_handler_test.go#47-63))
- Access token: HMAC-SHA256 signature, expires in 24 Hours.
- Refresh token: HMAC-SHA256 signature, expires in 7 Days.
- **Session verification**: Implemented via `auth.Middleware()` mapping. Retrieves the `accessToken` from request cookies:
  ```go
  accessToken, err := context.Cookie("accessToken")
  ```
  If validated, sets `"userID"` in the gin request context object `context.Set("userID", claims.UserID)` and passes control to downstream handlers.

### 4. WebSocket Synchronization (`WebSocket/`)
- Real-time client-hub implementation. Features:
  - **[Hub](file:///c:/Users/sarma/OneDrive/Desktop/GO/two/Server/Internal/WebSocket/hub.go#3-9)**: Coordinates active websocket standard connections (register, unregister, and channel broadcast).
  - **`Client`**: Represents a connection mapping to a specific `userID`, handling reader (`ReadPump`) and writer (`WritePump`) loops.
  - Integration with SQL databases and Actions is structured, but currently commented-out in Route Setup.

---

## 🗄️ Relational Database Schema (Inferred)

Based on database queries within repository structures:

### 1. `Users` Table
| Column Name | Database Type | Constraint | Notes |
| :--- | :--- | :--- | :--- |
| `Users_PK_UserID` | `VARCHAR` / `UUID` | Primary Key | Custom User Identifier |
| `Full_Name` | `VARCHAR` | Not Null | User's full descriptive display name |
| [Email](file:///c:/Users/sarma/OneDrive/Desktop/GO/two/Server/Internal/Handler/User.handler.go#61-80) | `VARCHAR` | Unique, Not Null | Email address |
| [Username](file:///c:/Users/sarma/OneDrive/Desktop/GO/two/Server/Internal/Handler/User.handler.go#80-100) | `VARCHAR` | Unique, Not Null | Credentials username logins |
| `Password` | `VARCHAR` | Not Null | Secured hash string credentials |

### 2. [Budget](file:///c:/Users/sarma/OneDrive/Desktop/GO/two/Server/Internal/Model/Budget.model.go#3-9) Table
| Column Name | Database Type | Constraint | Notes |
| :--- | :--- | :--- | :--- |
| `Budget_PK_BudgetID` | `VARCHAR` / `UUID` | Primary Key | Custom Budget uuid |
| `Budget_User` | `VARCHAR` / `UUID` | Foreign Key (`Users.Users_PK_UserID`) | User assigning reference |
| `Budget_SetDate` | `VARCHAR` / `TIMESTAMP` | Not Null | Date assigned |
| `Budget_Amount` | `DECIMAL` / `NUMBER` | Not Null | Statically allocated funds limit value |

### 3. [Category](file:///c:/Users/sarma/OneDrive/Desktop/GO/two/Server/Internal/Model/Category.model.go#3-8) Table
| Column Name | Database Type | Constraint | Notes |
| :--- | :--- | :--- | :--- |
| `Category_PK_CategoryID` | `VARCHAR` / `UUID` | Primary Key | Custom Unique identifier |
| `Category_Name` | `VARCHAR` | Unique, Not Null | e.g. "Food", "Transport" |
| `Category_Description` | `VARCHAR` | | Short notes |

### 4. [Expense](file:///c:/Users/sarma/OneDrive/Desktop/GO/two/Server/Internal/Model/Expense.model.go#3-11) Table
| Column Name | Database Type | Constraint | Notes |
| :--- | :--- | :--- | :--- |
| `Expense_PK_ExpenseID` | `VARCHAR` / `UUID` | Primary Key | Single transaction identifier |
| `Expense _ User` | `VARCHAR` / `UUID` | Foreign Key (`Users.Users_PK_UserID`) | Owning user *Note space in columnName* |
| `Expense_Amount` | `DECIMAL` / `NUMBER` | Not Null | Single transaction value |
| `Expense_Date` | `VARCHAR` / `TIMESTAMP` | Not Null | Transaction date details |
| `Expense_Category` | `VARCHAR` / `UUID` | Foreign Key ([Category](file:///c:/Users/sarma/OneDrive/Desktop/GO/two/Server/Internal/Model/Category.model.go#3-8)) | Category reference |
| `Expense_Description` | `VARCHAR` | | Memo notes |

---

## 🔗 Endpoints API Specification

All paths are prefix-grouped under `/api`.

### 🔓 Anonymous Endpoints
- **POST** `/api/users/create` - Creates a new user record.
- **POST** `/api/auth/login?username={usr}&password={pwd}` - Authenticates user, signs access and refresh tokens, and embeds them within HttpOnly Cookie settings.
- **POST** `/api/auth/refresh?refreshToken={token}` - Issues a fresh access token based on valid refresh token.
- **POST** `/api/auth/logout` - Discards credentials cookies.

### 🔒 Authenticated Endpoints (Verified via Cookie)
- **POST/GET/PUT** `/api/users`
  - `GET /` - Fetches active profile matching caller's cookie ID.
  - `GET /ByEmail/:email` - Queries details of alternative user by email.
  - `GET /ByUsername/:username` - Queries details of alternative user by username.
  - `PUT /update` - Updates profile options.
- **GET/POST/PUT** `/api/budget`
  - `GET /id/:id` - Retrieves target budget.
  - `GET /amount?amount={val}` - Returns user budgets with identical amounts.
  - `GET /date?date={date}` - Returns user budgets configured to a calendar date.
  - `GET /all` - Fetches all budgets registered to active user.
  - `POST /create` - Assigns a new monthly budget limit.
  - `PUT /update` - Edit budget limits.
- **GET/POST/PUT** `/api/expenses`
  - `GET /:id` - Fetches detailed expense transaction.
  - `GET /all` - Retrieval of user entire transaction log.
  - `GET /date?date={val}` - Get list matching a specific calendar date.
  - `GET /category?category={id}` - Get list categorised to Category reference.
  - `GET /amount?amount={val}` - Filters list by exact transaction values.
  - `GET /report` - Collects monthly, daily, and annual expense summaries grouped by category.
  - `POST /create` - Appends a transaction record.
  - `PUT /update` - Updates transaction history.
- **GET** `/api/category`
  - `GET /` - Lists all core category classifications available.
  - `GET /ByID/:id` - Resolves classification info by code.
  - `GET /ByName/:name` - Resolves classification info by label.

---

## 💻 Frontend Client Architecture (Angular)

The client application structure under `Client/PersonalExpenseTracking` is generated with modern **Angular CLI**:
- **Application config**: Configured in `app.config.ts` using standalone routing patterns.
- **Component Design**: Standalone directives (`standalone: true`).
- **Main views**:
  - `ExpenseTableComponent` is embedded statically inside the primary root configuration `app.component.ts`.
- **Note**: Currently, components are in boilerplate stages (e.g. `expense-table works!`). Routing arrays (`routes` in `app.routes.ts`) require populating to support views such as registration, logging-in, expense submissions, and dashboard actions.

---

## 💡 Recommendations & Roadmap

1. **Populate Angular Services**:
   - Create HTTP client service hooks querying endpoints `/api/auth/login`, `/api/expenses/report`, and `/api/budget/all`.
   - Incorporate route guards evaluating validity states before rendering restricted views.
2. **Standardize DB Columns**:
   - Note the space in SQL field reference key mapping `"Expense _ User"`. Standardizing name fields into consistent snake case names (e.g., `expense_user`) resolves potential parse bugs.
3. **Database Migrations**:
   - Establish formal migration configuration files (using tools like `golang-migrate`/`go-migrate`) to track schema states outside arbitrary repository queries.
4. **JWT Security improvements**:
   - Transition production secret keys from hardcoded values (`[]byte("secretKey")` and `[]byte("refreshKey")`) to runtime-injected environment variable parameters.
