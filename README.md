# Go API Boilerplate

A clean, beginner-friendly, and reusable Go REST API boilerplate built with Gin, GORM, PostgreSQL, and JWT Authentication.

## Features
- **Clean Architecture**: Domain-driven folder structure for easy scaling.
- **Gin Web Framework**: Fast and simple routing.
- **PostgreSQL & GORM**: Developer-friendly ORM with auto-migrations.
- **JWT Authentication**: Secure endpoints with Bearer tokens.
- **User CRUD & Todo CRUD**: Ready-to-use business logic with relationship examples.
- **Docker Ready**: Easy database setup using Docker Compose.

## Folder Structure
```text
go-api-boilerplate/
├── cmd/api/main.go           # Application entry point
├── internal/
│   ├── config/               # Environment variables config
│   ├── database/             # GORM connection and migrations
│   ├── middleware/           # Gin middlewares (JWT auth)
│   ├── modules/
│   │   ├── auth/             # Registration, Login
│   │   ├── users/            # User CRUD
│   │   └── todos/            # Todo CRUD (linked to users)
│   ├── router/               # Main router wiring
│   └── shared/               # Models and utilities (bcrypt, jwt)
├── docs/                     # Learning roadmap
└── ...
```

## Installation & Setup

1. **Clone the repository and enter the directory.**

2. **Start the PostgreSQL Database**
   Make sure you have Docker installed.
   ```bash
   docker-compose up -d
   ```

3. **Environment Variables**
   Create a `.env` file based on the example:
   ```bash
   cp .env.example .env
   ```

4. **Install Dependencies**
   ```bash
   go mod download
   ```

5. **Run the API**
   ```bash
   go run cmd/api/main.go
   ```
   The API will start on `http://localhost:8080`.

## API Endpoints

### Authentication
* `POST /api/v1/auth/register` - Register a new user
* `POST /api/v1/auth/login` - Login and receive JWT
* `GET /api/v1/auth/me` - Get current authenticated user (Protected)

### Users (Protected)
* `GET /api/v1/users` - Get all users
* `GET /api/v1/users/:id` - Get user by ID
* `PUT /api/v1/users/:id` - Update user
* `DELETE /api/v1/users/:id` - Delete user

### Todos (Protected)
* `POST /api/v1/todos` - Create a todo
* `GET /api/v1/todos` - Get your todos
* `GET /api/v1/todos/:id` - Get a specific todo
* `PUT /api/v1/todos/:id` - Update a todo
* `DELETE /api/v1/todos/:id` - Delete a todo

---

## Example Requests

### 1. Register a User
```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
-H "Content-Type: application/json" \
-d '{"name": "John Doe", "email": "john@example.com", "password": "password123"}'
```

### 2. Login
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
-H "Content-Type: application/json" \
-d '{"email": "john@example.com", "password": "password123"}'
```
*Note the `token` in the response for the next steps.*

### 3. Create a Todo
Replace `<YOUR_TOKEN>` with the token from the login response.
```bash
curl -X POST http://localhost:8080/api/v1/todos \
-H "Authorization: Bearer <YOUR_TOKEN>" \
-H "Content-Type: application/json" \
-d '{"title": "Learn Go", "description": "Study the Go API Boilerplate"}'
```

### 4. Get Your Todos
```bash
curl -X GET http://localhost:8080/api/v1/todos \
-H "Authorization: Bearer <YOUR_TOKEN>"
```

## Learning Roadmap
If you are new to Go backend development, check out the [Learning Roadmap](docs/LEARNING_ROADMAP.md) for a step-by-step guide on how this project works under the hood.
