# Gosaz Ecommerce Makefile

.PHONY: help install generate makemigrations migrate migrate-down migrate-status run test clean docker-up docker-down seed admin-ui run-go build-embed ui-test demo

ADMIN_UI_DIR := ../../admin/ui/web

# Default target
help:
	@echo "Gosaz Ecommerce - Available Commands:"
	@echo ""
	@echo "  make install       - Install dependencies and setup project"
	@echo "  make generate      - Generate code from models"
	@echo "  make makemigrations - Generate migrations from models for the configured driver"
	@echo "  make migrate       - Run database migrations"
	@echo "  make migrate-down  - Rollback last migration"
	@echo "  make migrate-status - Show migration status"
	@echo "  make run           - Start development server"
	@echo "  make test          - Run tests"
	@echo "  make clean         - Clean generated files and build artifacts"
	@echo "  make docker-up     - Start Docker containers"
	@echo "  make docker-down   - Stop Docker containers"
	@echo "  make seed          - Seed database with sample data"
	@echo "  make all           - Full setup (install, generate, migrate, run)"
	@echo "  make admin-ui      - Build the admin UI bundle (admin/ui/dist)"
	@echo "  make run-go        - Run the server with plain go run (serves built admin UI)"
	@echo "  make build-embed   - Production binary with the admin UI embedded"
	@echo "  make ui-test       - Run the Playwright admin suite"
	@echo "  make demo          - Build the admin UI and start the server"
	@echo ""

# Install dependencies
install:
	@echo "Installing dependencies..."
	go mod download
	go mod tidy
	@echo "Dependencies installed"

# Generate code from models
generate:
	@echo "Generating code..."
	saz generate
	@echo "Code generated"

makemigrations:
	@echo "Generating migrations..."
	saz migrate makemigrations initial --auto --with-down --models ./app

# Run migrations
migrate:
	@echo "Running migrations..."
	saz migrate up
	@echo "Migrations applied"

# Rollback migrations
migrate-down:
	@echo "Rolling back migration..."
	saz migrate rollback
	@echo "Migration rolled back"

# Show migration status
migrate-status:
	@echo "Migration status:"
	saz migrate status

# Start development server
run:
	@echo "Starting server..."
	saz runserver

# Run tests
test:
	@echo "Running tests..."
	go test -v ./...
	@echo "Tests complete"

# Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	go test -cover -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Clean generated files
clean:
	@echo "Cleaning..."
	find . -name "*_gen.go" -delete
	find . -name "*.test" -delete
	rm -f ecommerce
	rm -f coverage.out coverage.html
	@echo "Clean complete"

# Docker commands
docker-up:
	@echo "Starting Docker containers..."
	docker-compose up -d
	@echo "Containers started"

docker-down:
	@echo "Stopping Docker containers..."
	docker-compose down
	@echo "Containers stopped"

docker-logs:
	docker-compose logs -f

# Database commands
db-create:
	@echo "Creating database..."
	createdb ecommerce_db || echo "Database already exists"

db-drop:
	@echo "Dropping database..."
	dropdb ecommerce_db || echo "Database doesn't exist"

db-reset: db-drop db-create migrate
	@echo "Database reset complete"

# Seed database with sample data
seed:
	@echo "Seeding database..."
	go run scripts/seed.go
	@echo "Database seeded"

# The example admin login is configured through admin.username/admin.password.
superuser:
	@echo "This example uses the configured admin login; saz createsuperuser manages a separate identity user table."

# Build for production
build:
	@echo "Building production binary..."
	go build -o ecommerce -ldflags="-s -w" .
	@echo "Build complete: ./ecommerce"

# Admin UI commands
admin-ui:        ## Build the admin UI bundle (admin/ui/dist)
	cd $(ADMIN_UI_DIR) && npm ci && npm run build

run-go:          ## Run the server with plain `go run` (serves the built admin UI from ../../admin/ui/dist)
	go run .

build-embed: admin-ui   ## Production binary with the admin UI embedded
	go build -o ecommerce -ldflags="-s -w" .

ui-test:         ## Run the Playwright admin suite (needs Chrome; starts the server itself)
	cd ui-tests && npm ci && npx playwright test

demo: admin-ui run-go   ## One command: build the admin UI and start the server

# Full setup (for new developers)
setup: install generate makemigrations migrate
	@echo "Setup complete."
	@echo ""
	@echo "Next steps:"
	@echo "  1. Start the server: make run"
	@echo "  2. Visit http://localhost:8020/admin/ (or your configured port)"

# Complete workflow
all: setup seed run

# Development workflow (watch for changes)
dev:
	@echo "Starting development mode..."
	saz runserver --reload

# Lint code
lint:
	@echo "Running linters..."
	golangci-lint run ./...
	@echo "Linting complete"

# Format code
fmt:
	@echo "Formatting code..."
	go fmt ./...
	gofmt -s -w .
	@echo "Formatting complete"

# Check code
check:
	@echo "Running checks..."
	saz check
	go vet ./...
	@echo "Checks complete"

# Run everything (check, test, build)
ci: check test build
	@echo "CI pipeline complete"

# Show project stats
stats:
	@echo "Project Statistics:"
	@echo ""
	@echo "Models:"
	@find app -name "models.go" -exec wc -l {} + | tail -1
	@echo ""
	@echo "Generated Code:"
	@find app -name "*_gen.go" -exec wc -l {} + | tail -1 || echo "0 (run 'make generate')"
	@echo ""
	@echo "Tests:"
	@find . -name "*_test.go" -exec wc -l {} + | tail -1 || echo "0"
	@echo ""
	@echo "Total Lines of Code:"
	@find . -name "*.go" -not -name "*_gen.go" -not -path "*/vendor/*" -exec wc -l {} + | tail -1
