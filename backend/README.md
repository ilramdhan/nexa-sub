# NexaTasks - Backend

This directory contains the source code for the NexaTasks backend, a RESTful API built with Go and the Fiber framework.

## Tech Stack

-   **Language:** [Go (Golang)](https://go.dev/)
-   **Framework:** [Fiber](https://gofiber.io/)
-   **Database:** [PostgreSQL](https://www.postgresql.org/)
-   **ORM:** [GORM](https://gorm.io/)
-   **Authentication:** JWT
-   **API Documentation:** [Swagger](https://swagger.io/)

## Getting Started

### Prerequisites

-   Go (version 1.21 or newer)
-   A running PostgreSQL instance.

### Installation and Running

1.  **Navigate to the directory:**
    ```bash
    cd backend
    ```

2.  **Create Environment File:**
    Copy the example environment file and update it with your database credentials.
    ```bash
    cp .env.example .env
    ```

3.  **Install Dependencies:**
    ```bash
    go mod tidy
    ```

4.  **Run the Server:**
    ```bash
    go run ./cmd/server/main.go
    ```
    The server will start on the port specified in your `.env` file (default: `8080`).

## Database Seeding

The backend includes an automatic database seeder.

-   **How it works:** When the server starts, it checks if the `users` table in the database is empty.
-   **On an empty database:** If no users are found, the seeder will create one dummy user and 50 dummy tasks associated with that user.
-   **On a populated database:** If users already exist, the seeding process is skipped.

This is designed to help with initial setup and testing. The dummy user credentials are provided in the main project `README.md`.

## API Documentation

Once the server is running, the Swagger API documentation is available at `http://localhost:8080/swagger/index.html`.