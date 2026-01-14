# Keycloak Auth Service

A Go-based authentication service acting as a wrapper around Keycloak, backed by PostgreSQL. This service handles SSO, token management, and user/role administration.

## 🚀 Features

*   **Authentication**: Login, Refresh Token, Verify Token (Introspection), Logout.
*   **User Management**: Create and retrieve users.
*   **Role Management**: Create and retrieve roles.
*   **Architecture**: Clean Architecture using Go, Gin, GORM, and Gocloak.
*   **Infrastructure**: Dockerized Keycloak and PostgreSQL.

## 🛠️ Tech Stack

*   **Language**: Go 1.22+
*   **Web Framework**: Gin
*   **ORM**: GORM
*   **Identity Provider**: Keycloak
*   **Database**: PostgreSQL
*   **Keycloak Client**: Gocloak

## 📦 Prerequisites

*   Docker & Docker Compose
*   Go 1.22+ (for local development)

## 🔧 Setup & Installation

### 1. Start Infrastructure

Start Keycloak and PostgreSQL using Docker Compose.

```bash
docker-compose up -d
```

*   **Keycloak**: [http://localhost:8085](http://localhost:8085)
*   **Postgres**: Port `5433` (Host) -> `5432` (Container)

### 2. Configure Keycloak

1.  Access the Admin Console at [http://localhost:8085](http://localhost:8085) (User: `admin`, Pass: `admin`).
2.  Create a Realm named **`myrealm`**.
3.  Create a Client named **`go-client`**.
    *   **Access Type**: Public or Confidential (If Confidential, get the Client Secret).
    *   **Valid Redirect URIs**: `*` (for development).
4.  **Important**: Ensure the client has `Service Accounts Enabled` if you plan to use client-credentials for admin tasks, or assign appropriate roles to the admin user.

### 3. Run the Application

```bash
# Install dependencies
go mod tidy

# Run the server
go run cmd/server/main.go
```

## ⚙️ Configuration

You can configure the application using environment variables.

| Variable | Default | Description |
|s :--- | :--- | :--- |
| `PORT` | `8086` | Server listening port |
| `KEYCLOAK_URL` | `http://localhost:8085` | Keycloak server URL |
| `KEYCLOAK_REALM` | `myrealm` | Realm name |
| `KEYCLOAK_CLIENT_ID` | `go-client` | Client ID |
| `KEYCLOAK_CLIENT_SECRET` | `""` | Client Secret (Required for confidential clients) |
| `KEYCLOAK_ADMIN` | `admin` | Admin username (for user/role creation) |
| `KEYCLOAK_ADMIN_PASSWORD` | `admin` | Admin password |
| `POSTGRES_DSN` | `host=localhost...` | Postgres connection string |

## 🔌 API Documentation

### Authentication

#### Login (Create Token)
*   **POST** `/auth/login`
*   **Body**:
    ```json
    {
      "username": "user",
      "password": "password"
    }
    ```

#### Refresh Token
*   **POST** `/auth/refresh`
*   **Body**:
    ```json
    {
      "refresh_token": "<refresh_token>"
    }
    ```

#### Verify Token (Introspection)
*   **POST** `/auth/verify`
*   **Body**:
    ```json
    {
      "access_token": "<access_token>"
    }
    ```

#### Logout
*   **POST** `/auth/logout`
*   **Body**:
    ```json
    {
      "refresh_token": "<refresh_token>"
    }
    ```

### User Management

#### Create User
*   **POST** `/admin/users`
*   **Body**:
    ```json
    {
      "username": "jdoe",
      "firstName": "John",
      "lastName": "Doe",
      "email": "jdoe@example.com",
      "password": "securepassword"
    }
    ```

#### Get User
*   **GET** `/admin/users/:id`

### Role Management

#### Create Role
*   **POST** `/admin/roles`
*   **Body**:
    ```json
    {
      "name": "manager",
      "description": "Manager Role"
    }
    ```

#### Get Role
*   **GET** `/admin/roles/:name`

### Generic JWT (Non-Keycloak)

#### Generate Token
*   **POST** `/jwt/create`
*   **Body**:
    ```json
    {
      "user_id": "123",
      "username": "localuser",
      "email": "local@example.com",
      "roles": ["user"]
    }
    ```

#### Verify Token
*   **POST** `/jwt/verify`
*   **Body**:
    ```json
    {
      "token": "<jwt_token>"
    }
    ```

## 🗄️ Project Structure

```
.
├── cmd/
│   └── server/         # Main entry point
├── internal/
│   ├── config/         # Configuration loader
│   ├── handler/        # HTTP Handlers (Gin)
│   ├── model/          # Data models
│   ├── repository/     # Keycloak & DB interactions
│   └── service/        # Business logic
├── pkg/
│   └── db/             # Database connection
├── docker-compose.yml  # Docker services
└── README.md           # This file
```
