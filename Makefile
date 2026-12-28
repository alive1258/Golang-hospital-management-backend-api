.PHONY: help setup folders run build tidy test docker-up docker-down docker-logs clean seed migrate

# Default target
help:
	@echo "Hospital Management API — Available Commands"
	@echo ""
	@echo "  make setup         Create all folders and empty files"
	@echo "  make tidy          Run go mod tidy"
	@echo "  make run           Run the API server"
	@echo "  make build         Build binary to bin/api"
	@echo "  make test          Run all tests"
	@echo "  make migrate       Run database migrations (via app startup)"
	@echo "  make seed          Seed admin user"
	@echo "  make docker-up     Start postgres + redis + api"
	@echo "  make docker-down   Stop all containers"
	@echo "  make docker-logs   Tail container logs"
	@echo "  make clean         Remove build artifacts"
	@echo "  make folders       Only create folder structure"
	@echo "  make files         Only create empty files"

# ---------------------------------------------------------------
# Folder creation
# ---------------------------------------------------------------
folders:
	@mkdir -p cmd/api
	@mkdir -p config
	@mkdir -p internal/app
	@mkdir -p internal/database
	@mkdir -p internal/middleware
	@mkdir -p internal/modules/auth
	@mkdir -p internal/modules/patients
	@mkdir -p internal/modules/doctors
	@mkdir -p internal/modules/departments
	@mkdir -p internal/modules/appointments
	@mkdir -p internal/modules/medical_records
	@mkdir -p internal/modules/prescriptions
	@mkdir -p internal/modules/laboratory
	@mkdir -p internal/modules/billing
	@mkdir -p internal/modules/dashboard
	@mkdir -p internal/shared/errors
	@mkdir -p internal/shared/response
	@mkdir -p internal/shared/validator
	@mkdir -p internal/shared/pagination
	@mkdir -p internal/shared/utils
	@mkdir -p pkg/logger
	@echo "✅ Folder structure created"

# ---------------------------------------------------------------
# Empty file creation (touch)
# ---------------------------------------------------------------
files: folders
	@touch cmd/api/main.go
	@touch config/config.go
	@touch internal/app/app.go
	@touch internal/database/postgres.go
	@touch internal/database/migrate.go
	@touch internal/middleware/auth.go
	@touch internal/middleware/rbac.go
	@touch internal/middleware/logger.go
	@touch internal/modules/auth/model.go
	@touch internal/modules/auth/dto.go
	@touch internal/modules/auth/repository.go
	@touch internal/modules/auth/service.go
	@touch internal/modules/auth/handler.go
	@touch internal/modules/patients/model.go
	@touch internal/modules/patients/dto.go
	@touch internal/modules/patients/repository.go
	@touch internal/modules/patients/service.go
	@touch internal/modules/patients/handler.go
	@touch internal/modules/doctors/model.go
	@touch internal/modules/doctors/dto.go
	@touch internal/modules/doctors/repository.go
	@touch internal/modules/doctors/service.go
	@touch internal/modules/doctors/handler.go
	@touch internal/modules/departments/model.go
	@touch internal/modules/departments/dto.go
	@touch internal/modules/departments/repository.go
	@touch internal/modules/departments/service.go
	@touch internal/modules/departments/handler.go
	@touch internal/modules/appointments/model.go
	@touch internal/modules/appointments/dto.go
	@touch internal/modules/appointments/repository.go
	@touch internal/modules/appointments/service.go
	@touch internal/modules/appointments/handler.go
	@touch internal/modules/medical_records/model.go
	@touch internal/modules/medical_records/dto.go
	@touch internal/modules/medical_records/repository.go
	@touch internal/modules/medical_records/service.go
	@touch internal/modules/medical_records/handler.go
	@touch internal/modules/prescriptions/model.go
	@touch internal/modules/prescriptions/dto.go
	@touch internal/modules/prescriptions/repository.go
	@touch internal/modules/prescriptions/service.go
	@touch internal/modules/prescriptions/handler.go
	@touch internal/modules/laboratory/model.go
	@touch internal/modules/laboratory/dto.go
	@touch internal/modules/laboratory/repository.go
	@touch internal/modules/laboratory/service.go
	@touch internal/modules/laboratory/handler.go
	@touch internal/modules/billing/model.go
	@touch internal/modules/billing/dto.go
	@touch internal/modules/billing/repository.go
	@touch internal/modules/billing/service.go
	@touch internal/modules/billing/handler.go
	@touch internal/modules/dashboard/repository.go
	@touch internal/modules/dashboard/service.go
	@touch internal/modules/dashboard/handler.go
	@touch internal/shared/errors/errors.go
	@touch internal/shared/response/response.go
	@touch internal/shared/validator/validator.go
	@touch internal/shared/pagination/pagination.go
	@touch internal/shared/utils/utils.go
	@touch pkg/logger/logger.go
	@touch .env.example
	@touch .gitignore
	@touch Dockerfile
	@touch docker-compose.yml
	@touch Makefile
	@touch go.mod
	@touch README.md
	@echo "✅ All files created"

# ---------------------------------------------------------------
# One-shot setup
# ---------------------------------------------------------------
setup: files
	@echo "✅ Project scaffold ready. Add your code to each file."

# ---------------------------------------------------------------
# Go tooling
# ---------------------------------------------------------------
tidy:
	go mod tidy

run:
	go run ./cmd/api

build:
	@mkdir -p bin
	go build -o bin/api ./cmd/api
	@echo "✅ Binary built at bin/api"

test:
	go test ./... -v

migrate:
	@echo "Migrations run automatically on app startup"
	@echo "Start the app with: make run"

seed:
	@echo "Admin user is seeded automatically on startup"
	@echo "Email: admin@hospital.local | Password: Admin@12345"

# ---------------------------------------------------------------
# Docker
# ---------------------------------------------------------------
docker-up:
	docker compose up -d --build

docker-down:
	docker compose down

docker-logs:
	docker compose logs -f

# ---------------------------------------------------------------
# Cleanup
# ---------------------------------------------------------------
clean:
	rm -rf bin/
	rm -f api
	@echo "✅ Cleaned"