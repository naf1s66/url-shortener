.PHONY: run test fmt vet check help api-lint docker-build docker-run compose-up compose-down compose-ps compose-logs migrate migrate-version migrate-down migrate-goto migrate-local migrate-local-version migrate-local-down migrate-local-goto

# View all make commands
help:
	@echo "Available commands:"
	@echo "  make run              		  Start the Go server"
	@echo "  make test             		  Run automated tests"
	@echo "  make fmt              		  Format Go code"
	@echo "  make vet              		  Run static analysis"
	@echo "  make check            		  Run tests and static analysis"
	@echo "  make help             		  Show available commands"
	@echo "  make api-lint         		  Validate the OpenAPI specification"
	@echo "  make docker-build     		  Build docker image"
	@echo "  make docker-run       		  Rebuilds docker image and then runs container from built docker image"
	@echo "  make compose-up       		  Rebuild and start all services in the docker-compose setup"
	@echo "  make compose-down     		  Stop and remove all services in the docker-compose setup"
	@echo "  make compose-ps       		  View status of all services in the docker-compose setup"
	@echo "  make compose-logs     		  View logs of all services in the docker-compose setup"
	@echo "  make migrate          		  Run all pending migrations"
	@echo "  make migrate-version  		  View the current migration version"
	@echo "  make migrate-down     		  Rollback migrations"
	@echo "  make migrate-goto            Migrate to a specific version"
	@echo "  make migrate-local           Run pending migrations on local PostgreSQL"
	@echo "  make migrate-local-version   View local PostgreSQL migration version"
	@echo "  make migrate-local-down      Roll back local migrations (STEPS=1 by default)"
	@echo "  make migrate-local-goto      Migrate local PostgreSQL to VERSION=n"

LOAD_ENV = set -a; . ./.env; set +a;

# Read env and run program
run:
	@$(LOAD_ENV) go run .

# Run automated tests
test:
	go test ./...

# Format entire module
fmt:
	go fmt ./...

# Vet entire module
vet:
	go vet ./...

# Run test and static analysis in one go
check: test vet

# Validate the OpenAPI contract without requiring a global CLI installation.
api-lint:
	npx --yes @redocly/cli@2.67.1 lint docs/openapi.yaml --extends=spec

# Build the Docker runtime image
docker-build:
	docker build -t url-shortener:runtime .

# Build the image, then start the container
docker-run: docker-build
	docker run --rm   --name url-shortener-smoke  --network host --env-file .env  url-shortener:runtime

# Rebuild and start all services in the docker-compose setup
compose-up:
	docker compose up -d --build

# Stop and remove all services in the docker-compose setup
compose-down:
	docker compose down

# View status of all services in the docker-compose setup
compose-ps:
	docker compose ps

# View logs of all services in the docker-compose setup
compose-logs:
	docker compose logs -f

# Run all pending migrations
migrate:
	docker compose run --rm migrate up

# View the current migration version
migrate-version:
	docker compose run --rm migrate version

# Rollback migrations
# STEPS is 1 by default, but can be set to any positive integer to rollback multiple migrations.
STEPS ?= 1
migrate-down:
    # Checks empty STEPS variable.
	@if [ -z "$(STEPS)" ]; then \
		echo "STEPS is required"; \
		exit 1; \
	fi
	    # Checks if STEPS is not a positive integer
		@case "$(STEPS)" in \
		0*|*[!0-9]*) echo "STEPS must be a positive integer"; exit 1 ;; \
	esac
	docker compose run --rm migrate down $(STEPS)

# Migrate to a specific version
migrate-goto:
	@if [ -z "$(VERSION)" ]; then \
		echo "VERSION is required"; \
		exit 1; \
	fi
		@case "$(VERSION)" in \
		0*|*[!0-9]*) echo "VERSION must be a positive integer"; exit 1 ;; \
	esac
	docker compose run --rm migrate goto $(VERSION)

# Run all pending migrations in local PostgreSQL
migrate-local:
	@$(LOAD_ENV) "$$(go env GOPATH)/bin/migrate" \
		-path migrations \
		-database "$$DATABASE_URL" up

# View the current migration version of local PostgreSQL
migrate-local-version:
	@$(LOAD_ENV) "$$(go env GOPATH)/bin/migrate" \
		-path migrations \
		-database "$$DATABASE_URL" version

# Roll back migrations in local PostgreSQL
migrate-local-down:
	@if [ -z "$(STEPS)" ]; then \
		echo "STEPS is required"; \
		exit 1; \
	fi
	@case "$(STEPS)" in \
		0*|*[!0-9]*) echo "STEPS must be a positive integer"; exit 1 ;; \
	esac
	@$(LOAD_ENV) "$$(go env GOPATH)/bin/migrate" \
		-path migrations \
		-database "$$DATABASE_URL" down $(STEPS)

# Migrate local PostgreSQL to a specified version
migrate-local-goto:
	@if [ -z "$(VERSION)" ]; then \
		echo "VERSION is required"; \
		exit 1; \
	fi
	@case "$(VERSION)" in \
		0*|*[!0-9]*) echo "VERSION must be a positive integer"; exit 1 ;; \
	esac
	@$(LOAD_ENV) "$$(go env GOPATH)/bin/migrate" \
		-path migrations \
		-database "$$DATABASE_URL" goto $(VERSION)