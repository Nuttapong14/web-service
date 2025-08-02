
# Project Overview

This project is a web service for managing a book inventory. It is built with Go and uses the Fiber web framework, the GORM library for database interactions, and JWT for authentication. The application provides endpoints for user registration, login, and CRUD operations for books.

# Building and Running

To build and run the project, you will need to have Go installed on your system. You will also need to have a PostgreSQL database running.

1.  **Install dependencies:**

    ```bash
    go mod tidy
    ```

2.  **Set up environment variables:**

    Create a `.env` file in the root of the project with the following variables:

    ```
    DB_HOST=localhost
    DB_PORT=5432
    DB_USER=your_username
    DB_PASSWORD=your_password
    DB_NAME=your_database_name
    JWT_SECRET=your_jwt_secret
    ```

3.  **Run the application:**

    ```bash
    go run main.go
    ```

The application will be available at `http://localhost:8080`.

# Development Conventions

*   **Code Style:** The code follows standard Go formatting and conventions.
*   **Testing:** There are no tests in the project.
*   **API:** The API is documented in the `main.go` file.
*   **Authentication:** Authentication is handled by JWT. The `AuthMiddleware` function in `handler/auth_handler.go` protects the book routes.
*   **Database:** The database schema is defined in `model/model.go`. The `InitDB` function in `model/model.go` initializes the database connection and migrates the schema.
