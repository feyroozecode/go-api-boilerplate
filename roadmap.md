# Go API Boilerplate Implementation Plan

This project will serve as a clean, reusable, and beginner-friendly Go REST API boilerplate.

## 1. Goal of the Project
Create a robust starting point for future production-grade backend applications while remaining simple enough for learning. It will feature JWT authentication, User CRUD, and Todo list CRUD, following good architectural patterns.

## 2. Chosen Framework: Gin
We will use the **Gin** web framework for HTTP routing and middleware.

## 3. Why Gin?
Gin is selected over Uber Fx because:
*   **Beginner Friendly**: Gin is straightforward, highly documented, and widely used.
*   **Performance**: It is extremely fast and lightweight.
*   **Simplicity**: Uber Fx introduces Dependency Injection complexity which can be overwhelming for a foundational boilerplate. Gin keeps the control flow explicit and easy to trace.

## 4. Folder Structure
We will use a standard Go project layout with a clean modular structure:

```text
go-api-boilerplate/
├── cmd/
│   └── api/
│       └── main.go           # Application entry point
├── internal/
│   ├── config/               # Environment variables and configuration
│   ├── database/             # PostgreSQL connection setup via GORM
│   ├── middleware/           # Gin middlewares (e.g., JWT Auth)
│   ├── modules/
│   │   ├── auth/             # Auth Handlers, Services, DTOs, Routes
│   │   ├── users/            # User Handlers, Services, DTOs, Routes
│   │   └── todos/            # Todo Handlers, Services, DTOs, Routes
│   ├── router/               # Main Gin router setup
│   └── shared/               # Shared utilities, constants, or base models
├── pkg/                      # Reusable packages (e.g., password hashing, JWT utils)
├── docs/                     # Learning roadmap and other docs
├── .env.example              # Example environment variables
├── docker-compose.yml        # Docker compose for PostgreSQL
├── go.mod
├── go.sum
└── README.md
```

## 5. Main Modules
*   **Auth Module**: Handles registration, login, and `/me` endpoints.
*   **Users Module**: Handles User CRUD operations.
*   **Todos Module**: Handles Todo CRUD operations, linked to the authenticated user.

## 6. Database Choice
*   **Database**: PostgreSQL (via Docker Compose).
*   **ORM**: **GORM**. It provides a developer-friendly API for models, auto-migrations, and relationships, making it perfect for a boilerplate.

## 7. Authentication Flow
*   **Registration**: Accepts user details, hashes the password using `bcrypt`, and stores the user.
*   **Login**: Verifies credentials, generates a JSON Web Token (JWT) containing the user ID, and returns it.
*   **Protection**: A custom Gin middleware will extract the JWT from the `Authorization: Bearer <token>` header, validate it, and inject the `user_id` into the Gin context for subsequent handlers to use.

## 8. API Endpoints
*   **Auth**: `POST /api/v1/auth/register`, `POST /api/v1/auth/login`, `GET /api/v1/auth/me`
*   **Users**: `GET /api/v1/users`, `GET /api/v1/users/:id`, `PUT /api/v1/users/:id`, `DELETE /api/v1/users/:id`
*   **Todos**: `POST /api/v1/todos`, `GET /api/v1/todos`, `GET /api/v1/todos/:id`, `PUT /api/v1/todos/:id`, `DELETE /api/v1/todos/:id`

## 9. Implementation Steps
1.  **Project Setup**: Initialize `go.mod`, add dependencies (`gin`, `gorm`, `postgres`, `jwt`, `bcrypt`, `godotenv`).
2.  **Configuration & DB**: Implement `.env` loading and GORM DB connection.
3.  **Models & Utilities**: Create shared utilities (JWT, password) and GORM models.
4.  **Auth Module & Middleware**: Implement Auth service/handler and JWT middleware.
5.  **Users & Todos Modules**: Implement CRUD handlers and services.
6.  **Routing & App Wire-up**: Connect modules in the main router and `main.go`.
7.  **Documentation**: Write the `README.md` and `docs/LEARNING_ROADMAP.md`.

## 10. How the project can evolve
This boilerplate is structured by domain (inside `internal/modules/`). As the project grows:
*   New features just need a new folder in `modules/`.
*   You can easily swap GORM for `sqlc` by changing the implementation in the specific services, keeping the handlers intact.
*   The `cmd/api` pattern allows adding other entry points later (e.g., `cmd/worker` for background tasks or `cmd/cli`).

## User Review Required
Please review the proposed plan. If everything looks good, I will proceed with generating the project.
