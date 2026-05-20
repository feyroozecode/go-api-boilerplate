# Learning Roadmap for Go REST API Boilerplate

Welcome! This boilerplate is designed not just to be used, but to be understood. If you are a beginner to Go or backend development, follow this step-by-step roadmap to understand how everything works.

## Step 1: Go Basics Needed
Before diving into the code, you should understand:
*   **Variables, Structs, and Interfaces**: The building blocks of Go.
*   **Pointers**: Notice the `*` and `&` symbols in the code. We pass pointers to modify objects or avoid copying large structures.
*   **Modules**: `go.mod` and `go.sum` manage our dependencies (like Gin and GORM).

## Step 2: HTTP API Basics
*   **REST**: Representational State Transfer. We use HTTP verbs:
    *   `POST` (Create)
    *   `GET` (Read)
    *   `PUT` (Update)
    *   `DELETE` (Delete)
*   **JSON**: The language our API speaks. Look at `internal/shared/utils/response.go` to see how we format our answers.

## Step 3: Project Structure Explanation
We use a standard, domain-driven structure:
*   `cmd/api/main.go`: The starting point. It loads config, connects to the DB, and starts the server.
*   `internal/`: Private code for this project.
    *   `config/`: Loads `.env` variables.
    *   `database/`: Sets up PostgreSQL.
    *   `modules/`: Contains business logic grouped by domain (`auth`, `users`, `todos`).
        *   `handler.go`: Listens to HTTP requests and sends HTTP responses.
        *   `dto.go`: Defines the JSON structure we expect (Data Transfer Objects).
        *   `routes.go`: Maps URLs to Handlers.
    *   `router/`: Gathers all routes into one Gin engine.

## Step 4: Database Connection and Models
*   Open `internal/database/db.go`. We use **GORM** to connect to PostgreSQL.
*   GORM `AutoMigrate` automatically creates SQL tables based on our Go structs.
*   Open `internal/shared/models/models.go`. Look at the `gorm:"..."` and `json:"..."` tags. These tell GORM how to structure the database and Gin how to output JSON.

## Step 5: Authentication with JWT
*   **Registration** (`internal/modules/auth/handler.go`): We hash passwords using `bcrypt` before saving them. NEVER save plain text passwords.
*   **Login**: We check the password hash. If valid, we generate a **JWT (JSON Web Token)** (`internal/shared/utils/jwt.go`).
*   The token contains the `user_id` and an expiration time, signed with a secret key.

## Step 6: Middleware Protection
*   Open `internal/middleware/auth.go`.
*   A middleware is a function that runs *before* the handler.
*   Our auth middleware checks for the `Authorization: Bearer <token>` header, validates the JWT, extracts the `user_id`, and saves it inside the Gin context (`c.Set("user_id", userID)`).

## Step 7: CRUD Logic
*   Open `internal/modules/todos/handler.go`.
*   Look at `CreateTodo`. It retrieves the `user_id` from the context (placed there by the middleware) so it knows who owns the new task.
*   Look at `GetTodos` and `GetTodo`. We always add `Where("user_id = ?", userID)` to ensure users can only see their own data.

## Step 8: Running and Extending
1.  Read the `README.md` to run the project.
2.  **Try adding a new feature**: For example, a `Category` module for Todos.
    *   Create a `Category` model in `models.go`.
    *   Create `internal/modules/categories/`.
    *   Add `handler.go`, `dto.go`, and `routes.go`.
    *   Register it in `internal/router/router.go`.

## Step 9: API Documentation with Swagger
*   This project uses `swaggo/swag` to automatically generate API documentation.
*   Look at the comments above the handler functions (e.g., in `internal/modules/auth/handler.go`). These are declarative annotations.
*   The `swag init` command reads these comments and builds a `docs/` folder containing a JSON representation of our API.
*   The `swaggo/gin-swagger` middleware reads this JSON and hosts a beautiful web interface at `/swagger/index.html` where you can test the endpoints directly!
