# Hospital Management API

A scalable, modular, and production-oriented Hospital Management REST API built with **Go, Echo, PostgreSQL, and GORM**. The system provides centralized management of hospital operations, including patient registration, doctor management, appointment scheduling, medical records, prescriptions, laboratory services, billing, and administrative analytics.

Designed with clean architecture principles, modular domain separation, secure authentication, and role-based access control (RBAC).

---

## Table of Contents

- [Overview](#overview)
- [Key Features](#key-features)
- [Technology Stack](#technology-stack)
- [System Architecture](#system-architecture)
- [Project Structure](#project-structure)
- [Core Modules](#core-modules)
- [User Roles & Permissions](#user-roles--permissions)
- [Getting Started](#getting-started)
- [Environment Variables](#environment-variables)
- [Database Setup](#database-setup)
- [Running the Application](#running-the-application)
- [Docker Deployment](#docker-deployment)
- [API Endpoints](#api-endpoints)
- [API Response Format](#api-response-format)
- [Error Handling](#error-handling)
- [Security](#security)
- [Development Commands](#development-commands)
- [Testing](#testing)
- [Development Guidelines](#development-guidelines)
- [Future Improvements](#future-improvements)
- [License](#license)

---

## Overview

The Hospital Management API is a backend system designed to simplify and centralize hospital administration and clinical workflows.

It provides RESTful endpoints for managing hospital resources while maintaining data consistency, security, and maintainability.

The application follows a layered architecture:

- **Handler Layer:** Handles HTTP requests, input parsing, validation, and responses.
- **Service Layer:** Contains business rules and application logic.
- **Repository Layer:** Manages database operations and persistence.
- **Model Layer:** Defines database entities and relationships.
- **Middleware Layer:** Handles authentication, authorization, logging, and request processing.

The modular structure allows individual features to evolve independently while maintaining a consistent application architecture.

## Key Features

### Authentication & Authorization

- User registration and authentication.
- Secure password hashing.
- JWT-based authentication.
- Role-based access control.
- Protected API endpoints.
- Token validation and refresh support.

### Patient Management

- Patient registration and profile management.
- Patient information retrieval and updates.
- Patient search and filtering.
- Paginated patient listings.
- Patient medical history association.

### Doctor Management

- Doctor registration and profile management.
- Department assignments.
- Doctor availability management.
- Doctor search and filtering.
- Doctor schedule management.

### Department Management

- Create and manage hospital departments.
- Department information management.
- Associate doctors with departments.
- Department-based filtering.

### Appointment Management

- Book patient appointments.
- Assign doctors to appointments.
- Manage appointment schedules.
- Prevent conflicting bookings.
- Cancel and update appointments.
- Track appointment statuses.

### Medical Records

- Maintain patient medical histories.
- Store diagnosis information.
- Manage clinical notes.
- Associate records with doctors and patients.
- Retrieve historical medical information.

### Prescription Management

- Create and manage prescriptions.
- Associate prescriptions with medical records.
- Manage medication instructions.
- Track prescription information.

### Laboratory Management

- Manage laboratory tests.
- Create laboratory test orders.
- Record laboratory results.
- Track test statuses.
- Associate test results with patients.

### Billing & Payments

- Generate patient invoices.
- Manage billing records.
- Track payment statuses.
- Maintain payment history.
- Calculate invoice totals.

### Dashboard & Analytics

- Total patient statistics.
- Doctor and department statistics.
- Appointment analytics.
- Billing summaries.
- Hospital operational insights.

---

## Technology Stack

| Technology        | Purpose                       |
| ----------------- | ----------------------------- |
| Go                | Backend programming language  |
| Echo              | HTTP framework                |
| PostgreSQL        | Relational database           |
| GORM              | ORM and database operations   |
| JWT               | Authentication                |
| bcrypt            | Password hashing              |
| Validator         | Request validation            |
| Zap               | Structured logging            |
| Docker            | Application containerization  |
| Docker Compose    | Local development environment |
| Swagger / OpenAPI | API documentation             |
| Git               | Version control               |

---

## System Architecture

The application follows a modular, layered architecture inspired by Clean Architecture and Domain-Driven Design principles.

```text
                    Client Applications
                            |
                            v
                     HTTP REST API
                            |
                            v
                    Echo HTTP Router
                            |
                            v
                       Middleware
                  /        |        \
             Logger    JWT Auth     RBAC
                  \        |        /
                            |
                            v
                     Handler Layer
                            |
                            v
                      Service Layer
                     (Business Logic)
                            |
                            v
                    Repository Layer
                            |
                            v
                     GORM / PostgreSQL
                            |
                            v
                       Database
```

### Module Architecture

Each business module follows a consistent internal structure:

```text
patients/
├── model.go
├── dto.go
├── repository.go
├── service.go
└── handler.go
```

| File          | Responsibility                       |
| ------------- | ------------------------------------ |
| model.go      | Database entities and relationships  |
| dto.go        | Request and response data structures |
| repository.go | Database queries and persistence     |
| service.go    | Business logic and validation        |
| handler.go    | HTTP request and response handling   |

---

## Project Structure

```text
hospital-management-api/
│
├── cmd/
│   └── api/
│       └── main.go
│
├── config/
│   └── config.go
│
├── internal/
│   ├── app/
│   │   └── app.go
│   │
│   ├── database/
│   │   ├── postgres.go
│   │   └── migrate.go
│   │
│   ├── middleware/
│   │   ├── auth.go
│   │   ├── rbac.go
│   │   └── logger.go
│   │
│   ├── modules/
│   │   ├── auth/
│   │   │   ├── model.go
│   │   │   ├── dto.go
│   │   │   ├── repository.go
│   │   │   ├── service.go
│   │   │   └── handler.go
│   │   │
│   │   ├── patients/
│   │   ├── doctors/
│   │   ├── departments/
│   │   ├── appointments/
│   │   ├── medical_records/
│   │   ├── prescriptions/
│   │   ├── laboratory/
│   │   ├── billing/
│   │   └── dashboard/
│   │
│   └── shared/
│       ├── errors/
│       ├── response/
│       ├── validator/
│       ├── pagination/
│       └── utils/
│
├── pkg/
│   └── logger/
│       └── logger.go
│
├── .env.example
├── .gitignore
├── Dockerfile
├── docker-compose.yml
├── Makefile
├── go.mod
└── README.md
```

---

## Core Modules

| Module          | Description                        |
| --------------- | ---------------------------------- |
| Auth            | Authentication and user management |
| Patients        | Patient registration and profiles  |
| Doctors         | Doctor profiles and availability   |
| Departments     | Hospital department management     |
| Appointments    | Appointment scheduling             |
| Medical Records | Patient clinical records           |
| Prescriptions   | Medication prescriptions           |
| Laboratory      | Lab tests and results              |
| Billing         | Invoices and payment tracking      |
| Dashboard       | Operational analytics              |

---

## User Roles & Permissions

The system is designed to support role-based authorization.

| Role           | Responsibilities                                             |
| -------------- | ------------------------------------------------------------ |
| Admin          | Manage hospital operations and system users                  |
| Doctor         | Manage appointments, medical records, and prescriptions      |
| Nurse          | Access authorized patient information and clinical workflows |
| Receptionist   | Register patients and manage appointments                    |
| Lab Technician | Manage laboratory tests and results                          |
| Accountant     | Manage invoices and payments                                 |
| Patient        | Access their own profile and authorized records              |

Permissions should be enforced at the backend level, not just in client applications.

---

## Getting Started

### Prerequisites

Ensure the following tools are installed:

- Go 1.23+
- PostgreSQL 15+
- Git
- Docker (optional)
- Docker Compose (optional)

### 1. Clone the Repository

```bash
git clone https://github.com/alive1258/hospital-management-api.git

cd hospital-management-api
```

### 2. Install Dependencies

```bash
go mod download
```

### 3. Configure Environment Variables

Create your local environment file:

```bash
cp .env.example .env
```

Update the database and application configuration according to your environment.

### 4. Run Database Migrations

```bash
go run ./cmd/api
```

The application should initialize its configured database migrations during startup, if that behavior is implemented.

### 5. Start the Application

```bash
go run ./cmd/api
```

The API will be available at:

```text
http://localhost:8080
```

---

## Environment Variables

Example `.env.example` configuration:

```env
# Application
APP_NAME=Hospital Management API
APP_ENV=development
APP_PORT=8080
APP_DEBUG=true

# PostgreSQL
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=hospital_management
DB_SSLMODE=disable

# JWT
JWT_SECRET=replace_with_a_secure_secret
JWT_ACCESS_TOKEN_EXPIRY=15m
JWT_REFRESH_TOKEN_EXPIRY=168h

# Logging
LOG_LEVEL=debug
LOG_FORMAT=json
```

**Security:** Never commit your actual `.env` file or production secrets to GitHub.

---

## Database Setup

Create the PostgreSQL database:

```sql
CREATE DATABASE hospital_management;
```

The application uses PostgreSQL through GORM.

Recommended database entities:

```text
users
patients
doctors
departments
appointments
medical_records
prescriptions
prescription_items
laboratory_tests
laboratory_orders
laboratory_results
invoices
payments
```

Use appropriate foreign keys, indexes, unique constraints, and transactions to maintain relational integrity.

---

## Running the Application

### Development

```bash
go run ./cmd/api
```

### Build

```bash
go build -o bin/api ./cmd/api
```

### Run Binary

```bash
./bin/api
```

### Run with Environment Configuration

```bash
APP_ENV=production go run ./cmd/api
```

---

## Docker Deployment

### Build and Start Containers

```bash
docker compose up --build
```

### Run in Detached Mode

```bash
docker compose up -d --build
```

### View Logs

```bash
docker compose logs -f
```

### Stop Containers

```bash
docker compose down
```

### Remove Containers and Volumes

```bash
docker compose down -v
```

**Warning:** The last command removes persisted database volumes and can delete local database data.

---

## API Endpoints

Base URL:

```text
/api/v1
```

The following is the intended API route design.

### Authentication

| Method | Endpoint       | Description          |
| ------ | -------------- | -------------------- |
| POST   | /auth/register | Register user        |
| POST   | /auth/login    | Authenticate user    |
| POST   | /auth/refresh  | Refresh access token |
| POST   | /auth/logout   | Logout user          |

### Patients

| Method | Endpoint      | Description         |
| ------ | ------------- | ------------------- |
| POST   | /patients     | Register patient    |
| GET    | /patients     | Get all patients    |
| GET    | /patients/:id | Get patient details |
| PUT    | /patients/:id | Update patient      |
| DELETE | /patients/:id | Delete patient      |

### Doctors

| Method | Endpoint     | Description        |
| ------ | ------------ | ------------------ |
| POST   | /doctors     | Create doctor      |
| GET    | /doctors     | Get all doctors    |
| GET    | /doctors/:id | Get doctor details |
| PUT    | /doctors/:id | Update doctor      |
| DELETE | /doctors/:id | Delete doctor      |

### Departments

| Method | Endpoint         | Description       |
| ------ | ---------------- | ----------------- |
| POST   | /departments     | Create department |
| GET    | /departments     | Get departments   |
| GET    | /departments/:id | Get department    |
| PUT    | /departments/:id | Update department |
| DELETE | /departments/:id | Delete department |

### Appointments

| Method | Endpoint                 | Description        |
| ------ | ------------------------ | ------------------ |
| POST   | /appointments            | Book appointment   |
| GET    | /appointments            | Get appointments   |
| GET    | /appointments/:id        | Get appointment    |
| PATCH  | /appointments/:id/status | Update status      |
| DELETE | /appointments/:id        | Cancel appointment |

### Medical Records

| Method | Endpoint             | Description           |
| ------ | -------------------- | --------------------- |
| POST   | /medical-records     | Create medical record |
| GET    | /medical-records     | Get medical records   |
| GET    | /medical-records/:id | Get record details    |
| PUT    | /medical-records/:id | Update medical record |

### Prescriptions

| Method | Endpoint           | Description         |
| ------ | ------------------ | ------------------- |
| POST   | /prescriptions     | Create prescription |
| GET    | /prescriptions     | Get prescriptions   |
| GET    | /prescriptions/:id | Get prescription    |
| PUT    | /prescriptions/:id | Update prescription |

### Laboratory

| Method | Endpoint                       | Description            |
| ------ | ------------------------------ | ---------------------- |
| POST   | /laboratory/tests              | Create laboratory test |
| GET    | /laboratory/tests              | Get laboratory tests   |
| POST   | /laboratory/orders             | Create test order      |
| GET    | /laboratory/orders/:id         | Get test order         |
| PATCH  | /laboratory/orders/:id/results | Record test results    |

### Billing

| Method | Endpoint              | Description    |
| ------ | --------------------- | -------------- |
| POST   | /billing/invoices     | Create invoice |
| GET    | /billing/invoices     | Get invoices   |
| GET    | /billing/invoices/:id | Get invoice    |
| POST   | /billing/payments     | Record payment |
| GET    | /billing/payments     | Get payments   |

### Dashboard

| Method | Endpoint                | Description            |
| ------ | ----------------------- | ---------------------- |
| GET    | /dashboard/overview     | Hospital overview      |
| GET    | /dashboard/patients     | Patient statistics     |
| GET    | /dashboard/appointments | Appointment statistics |
| GET    | /dashboard/revenue      | Revenue statistics     |

_Note: These endpoints describe the planned API contract. Actual availability depends on implementation and route registration._

---

## API Response Format

### Successful Response

```json
{
  "success": true,
  "message": "Patient retrieved successfully",
  "data": {
    "id": 1,
    "first_name": "John",
    "last_name": "Doe",
    "email": "john@example.com"
  }
}
```

### Paginated Response

```json
{
  "success": true,
  "message": "Patients retrieved successfully",
  "data": {
    "items": [],
    "pagination": {
      "page": 1,
      "limit": 10,
      "total": 100,
      "total_pages": 10
    }
  }
}
```

### Error Response

```json
{
  "success": false,
  "message": "Validation failed",
  "errors": [
    {
      "field": "email",
      "message": "Invalid email address"
    }
  ]
}
```

---

## Error Handling

The API uses centralized error handling to maintain consistent responses.

Common HTTP status codes:

| Status | Meaning               |
| ------ | --------------------- |
| 200    | OK                    |
| 201    | Created               |
| 204    | No Content            |
| 400    | Bad Request           |
| 401    | Unauthorized          |
| 403    | Forbidden             |
| 404    | Not Found             |
| 409    | Conflict              |
| 422    | Unprocessable Entity  |
| 500    | Internal Server Error |

---

## Security

Security is a critical requirement for hospital management systems.

The architecture is designed to support:

- JWT-based authentication.
- Secure password hashing.
- Role-based authorization.
- Request payload validation.
- SQL injection protection through parameterized ORM queries.
- Environment-based secret management.
- Restricted access to patient medical records.
- Audit trails for sensitive operations.
- HTTPS in production environments.
- Database backup and recovery procedures.

Medical and patient information should only be accessible to authorized users with appropriate permissions.

---

## Development Commands

| Command               | Description                   |
| --------------------- | ----------------------------- |
| `go run ./cmd/api`    | Start development server      |
| `go build ./...`      | Build all packages            |
| `go test ./...`       | Run all tests                 |
| `go test -v ./...`    | Run tests with verbose output |
| `go test -race ./...` | Detect data races             |
| `go vet ./...`        | Analyze Go code               |
| `go fmt ./...`        | Format Go source files        |
| `go mod tidy`         | Clean dependencies            |
| `go mod download`     | Download dependencies         |

---

## Testing

The project should include unit tests, integration tests, and API-level tests.

Recommended testing coverage:

- Authentication and authorization.
- Patient registration and updates.
- Doctor and department management.
- Appointment scheduling and conflict detection.
- Medical record access permissions.
- Prescription management.
- Laboratory workflows.
- Invoice and payment calculations.
- Database transaction handling.
- API request validation.

Run tests:

```bash
go test ./...
```

Run race detection:

```bash
go test -race ./...
```

---

## Development Guidelines

To maintain code quality and consistency:

1. Follow Go naming conventions and idiomatic Go practices.
2. Keep handlers thin and business logic inside services.
3. Keep database queries inside repositories.
4. Validate incoming request payloads.
5. Use dependency injection between application layers.
6. Avoid exposing database models directly in API responses.
7. Use database transactions for multi-step financial and clinical operations.
8. Apply RBAC and ownership checks to sensitive resources.
9. Write unit and integration tests for business-critical functionality.
10. Document API changes and maintain backward compatibility.

### Git Commit Convention

This project follows Conventional Commits.

```text
feat: add new functionality
fix: resolve application bugs
refactor: improve code structure
test: add or update tests
docs: update documentation
chore: maintain project configuration
perf: improve application performance
```

Example:

```bash
git commit -m "feat(appointments): prevent conflicting doctor bookings"
```

---

## Future Improvements

Potential enhancements for future development:

- Real-time appointment notifications.
- Email and SMS notifications.
- Online payment gateway integration.
- Medical report file uploads.
- Advanced hospital analytics.
- Pharmacy and inventory management.
- Insurance claim management.
- Electronic health record interoperability.
- Multi-branch hospital support.
- Redis caching.
- Background job processing.
- Automated database backup.
- Comprehensive audit logging.

---

## License

This project is licensed under the MIT License.

See the [LICENSE](LICENSE) file for details.

---

## Author

**Zamirul Kabir**

Software Engineer | Backend Development | Go | Node.js | Python

- GitHub: [@alive1258](https://github.com/alive1258)
- LinkedIn: [Zamirul Kabir](https://www.linkedin.com/in/zamirul-kabir-575a41279/)
- Portfolio: [Personal Portfolio](https://alive1258.github.io/portfolio-zamirul-kabir)

---

**Built with Go, PostgreSQL, and a focus on scalable backend engineering.**
