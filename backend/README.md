# Task Management System - Backend

This directory contains the backend service for the Task Management System. It is a RESTful API built with Go, designed to handle user authentication, task management, and more.

## Features

- **User Authentication**: Secure user registration and login using JWT (JSON Web Tokens).
- **Password Security**: Passwords are automatically hashed using `bcrypt`.
- **Task Management**: Full CRUD (Create, Read, Update, Delete) functionality for tasks.
- **Advanced Task Queries**: Endpoints to filter tasks by status, sort by deadline, search by title/description, and paginate results.
- **Role-Based Access Control (RBAC)**: Differentiates between `admin` and `user` roles. Admins can view and manage all tasks and users, while users can only manage their own.
- **API Security**: Implements middleware for route protection and API rate limiting.
- **Interactive API Documentation**: Automatically generated, interactive API documentation via Swagger.

## Technologies

- **Go**: The core programming language.
- **Fiber**: A fast and expressive web framework for Go.
- **PostgreSQL**: The relational database for data persistence.
- **GORM**: A developer-friendly ORM library for Go.
- **`golang-jwt`**: For generating and validating JWTs.
- **`godotenv`**: For managing environment variables in development.
- **`swaggo/swag`**: For generating Swagger 2.0 documentation.

## Folder Structure

The backend follows a standard Go project layout to ensure scalability and maintainability:

```
/backend
├── /cmd/server/main.go    # Main application entry point.
├── /internal/             # All core application logic.
│   ├── /auth/             # Authentication (register, login) logic.
│   ├── /config/           # Environment configuration loading.
│   ├── /database/         # Database connection and GORM migrations.
│   ├── /dto/              # Data Transfer Objects for API requests/responses.
│   ├── /middleware/       # API middleware (e.g., JWT protection).
│   ├── /models/           # GORM database models.
│   └── /task/             # Task management (CRUD) logic.
├── /pkg/                  # Utility packages (currently empty).
├── /docs/                 # Auto-generated Swagger documentation files.
├── go.mod                 # Go module dependencies.
└── README.md              # This file.
```

## API Documentation

Once the server is running, the interactive Swagger UI is available at:

`http://localhost:8080/swagger/index.html`

This UI allows you to explore all available endpoints, view their models, and test them directly from your browser.

## Getting Started

Follow these steps to get the backend server running locally.

### 1. Prerequisites

- Go (version 1.18 or higher)
- PostgreSQL server running.

### 2. Clone the Repository

```bash
git clone <repository-url>
cd <repository-folder>/backend
```

### 3. Configure Environment Variables

Create a `.env` file in the `backend` directory by copying the example file:

```bash
cp .env.example .env
```

Now, open the `.env` file and fill in the details, especially for your database connection and a secure `JWT_SECRET_KEY`.

```env
# Server Configuration
SERVER_PORT=8080
API_VERSION=v1

# Database Configuration (PostgreSQL)
DB_HOST=localhost
DB_PORT=5433 # Or your postgres port
DB_USER=your_db_user
DB_PASSWORD=your_db_password
DB_NAME=your_db_name
DB_SSLMODE=disable

# JWT Configuration
JWT_SECRET_KEY=your_super_secret_key

# Rate Limiter Configuration
RATE_LIMITER_REQUESTS=100
RATE_LIMITER_DURATION_MINUTES=1
```

### 4. Create the Database

Ensure you have created a database in PostgreSQL with the same name you specified in `DB_NAME` in your `.env` file.

### 5. Install Dependencies

This command will download all the necessary Go modules.

```bash
go mod tidy
```

### 6. Run the Server

This command will compile and run the application.

```bash
go run cmd/server/main.go
```

The server should now be running on the port specified in your `.env` file (default: `8080`).

## Running Tests

The project is equipped with a full suite of integration tests that run against a separate test database to ensure code quality and prevent regressions.

### 1. Create a Test Database

Before running the tests for the first time, you must create a second, empty database. The name must be the `DB_NAME` from your `.env` file, with `_test` appended to it.

For example, if `DB_NAME=task_management_db`, you must create a database named `task_management_db_test`.

### 2. Run the Test Command

From the `backend` directory, run the following command:

```bash
go test -v ./...
```

This will run all tests in the project and show a detailed output.
