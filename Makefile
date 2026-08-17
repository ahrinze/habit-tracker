# Variables
DB_DSN = postgresql://postgres:postgres@localhost:5432/habit_tracker?sslmode=disable

# Go Workflow Commands
run:
	go run ./cmd/api/main.go

tidy:
	go mod download
	go mod tidy

# Seed workflow
seed:
	go run ./cmd/seed/main.go

# Database Migration Commands
migrate-up:
	migrate -database "${DB_DSN}" -path migrations up

migrate-down:
	migrate -database "${DB_DSN}" -path migrations down

migrate-status:
	migrate -database "$(DB_DSN)" -path migrations version

migrate-create:
	@if [ -z "${NAME}" ]; then \
		echo "Please provide a migration name: make migrate-create NAME=your_migration_name"; \
		exit 1;\
	fi
	migrate create -ext sql -dir migrations -seq ${NAME}