# GORM Book API

This project is a web service for managing a book inventory. It is built with Go and uses the Fiber web framework, the GORM library for database interactions, and JWT for authentication.

## Features

*   User registration and login
*   JWT-based authentication
*   CRUD operations for books
*   PostgreSQL database

## Getting Started

### Prerequisites

*   Go (version 1.18 or later)
*   PostgreSQL
*   Docker (optional)

### Installation

1.  Clone the repository:

    ```bash
    git clone https://github.com/Nuttapong14/gorm.git
    ```

2.  Install dependencies:

    ```bash
    go mod tidy
    ```

3.  Set up environment variables:

    Create a `.env` file in the root of the project with the following variables:

    ```
    DB_HOST=localhost
    DB_PORT=5432
    DB_USER=your_username
    DB_PASSWORD=your_password
    DB_NAME=your_database_name
    JWT_SECRET=your_jwt_secret
    ```

4.  Run the application:

    ```bash
    go run main.go
    ```

The application will be available at `http://localhost:8080`.

### Docker

You can also run the application using Docker:

1.  Build the Docker image:

    ```bash
    docker-compose build
    ```

2.  Run the Docker container:

    ```bash
    docker-compose up
    ```

The application will be available at `http://localhost:8080`.

## API Endpoints

The following API endpoints are available:

| Method | Endpoint         | Description                |
| ------ | ---------------- | -------------------------- |
| POST   | `/register`      | Register a new user        |
| POST   | `/login`         | Login a user               |
| POST   | `/api/books`     | Create a new book          |
| GET    | `/api/books`     | Get all books              |
| GET    | `/api/books/:id` | Get a book by ID           |
| PUT    | `/api/books/:id` | Update a book by ID        |
| DELETE | `/api/books/:id` | Delete a book by ID        |

## Contributing

Contributions are welcome! Please feel free to submit a pull request.

## License

This project is licensed under the MIT License. See the `LICENSE` file for details.
