# User Management API (Go, GoFiber, MySQL, SQLC, Uber Zap)

A robust RESTful API built in Go using the GoFiber framework to manage users, calculate ages dynamically based on their Date of Birth (DOB), validate inputs, log structured requests, and support pagination.

---

## 🔧 Tech Stack

- **Language**: Go
- **Web Framework**: [GoFiber v2](https://gofiber.io/)
- **Database**: MySQL 8.0
- **DB Access Code Generator**: [SQLC](https://sqlc.dev/)
- **Logger**: [Uber Zap](https://github.com/uber-go/zap)
- **Input Validator**: [go-playground/validator v10](https://github.com/go-playground/validator)
- **Containerization**: Docker & Docker Compose

---

## 🗂️ Project Structure

```
.
├── Dockerfile                  # Multi-stage Docker build configuration
├── docker-compose.yml          # Container configuration (MySQL + API)
├── sqlc.yaml                   # SQLC database access layer configuration
├── TEST.md                     # Step-by-step Thunder Client testing instructions
├── README.md                   # Setup and execution guide
├── cmd/
│   └── server/
│       └── main.go             # Application entry point & startup migrations
├── config/
│   └── config.go               # Environment configuration loader
├── db/
│   ├── migrations/             # Database DDL migration files
│   │   └── 000001_create_users_table.up.sql
│   ├── sqlc/                   # SQLC generated code
│   └── query.sql               # Raw SQL query declarations
└── internal/
    ├── handler/                # HTTP route controllers & request binders
    ├── logger/                 # Uber Zap logger configuration
    ├── middleware/             # Request ID & logging middlewares
    ├── models/                 # Request/response models & validation schema
    ├── repository/             # Database access implementation
    ├── routes/                 # Endpoint routing configuration
    └── service/                # Business logic & dynamic age calculation
```

---

## 📋 Prerequisites & Dependency Verification

Before running the project, make sure the required tools are installed on your machine.

### 1. Check if Go is installed
To run the project locally or execute unit tests, you need Go.
```bash
go version
```
*If not installed, download it from the [Official Go Downloads](https://go.dev/dl/).*

### 2. Check if Docker & Docker Compose are installed
To run the project containerized (with the MySQL database), you need Docker.
```bash
docker --version
docker-compose --version
```
*If not installed, download and install [Docker Desktop](https://www.docker.com/products/docker-desktop/).*

### 3. Check if SQLC is installed (Optional - for generating DB code)
SQLC compiles SQL queries into type-safe Go code. It is only needed if you modify SQL queries in `/db/query.sql` or schemas.
```bash
sqlc version
```
*If not installed, install it using Homebrew: `brew install sqlc` or via Go: `go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest`.*

---

## 🚀 How to Initialize and Run the Project

### Option A: The Quick Way (Using Docker Compose)

The easiest way to boot up both the MySQL database and the API is using Docker Compose:

1. **Start the containers**:
   ```bash
   docker-compose up --build -d
   ```
   *This command automatically pulls MySQL, builds the API binary, initializes the database tables (self-executing migrations on startup), and starts the server on port `8080`.*

2. **Verify status**:
   ```bash
   docker-compose ps
   ```

3. **View logs**:
   ```bash
   docker-compose logs -f api
   ```

4. **Shutdown the services**:
   ```bash
   docker-compose down -v
   ```

---

### Option B: Local Development Run (Step-by-Step)

If you prefer to run the Go application natively on your host machine:

1. **Start the MySQL Database via Docker**:
   ```bash
   docker-compose up -d db
   ```
   *This will run only the MySQL instance mapping port `3306`.*

2. **Initialize Go Modules and Install Dependencies**:
   ```bash
   go mod init well-found-api
   go mod tidy
   ```

3. **Generate SQLC DB Access Code**:
   ```bash
   sqlc generate
   ```
   *This generates helper models and query methods under `db/sqlc/`.*

4. **Run the Server**:
   ```bash
   go run cmd/server/main.go
   ```
   *The server starts on port `8080` (configured in `.env` or `config.go`). Self-migrations run automatically on start.*

---

## 🧪 Running Unit Tests

We have implemented unit tests for the dynamic age calculation logic. Run them using Go's testing framework:

```bash
go test ./internal/service/... -v
```

---

## 📬 Testing the API

For step-by-step HTTP request details (endpoints, body formatting, and expected outputs) to configure your **Thunder Client**, please refer to the [TEST.md](file:///Users/nagi/Downloads/COMPANY/WELL-FOUND/TEST.md) file.
