.PHONY: run test fmt vet check help api-lint docker-build docker-run compose-up compose-down compose-ps compose-logs

# View all make commands
help:
	@echo "Available commands:"
	@echo "  make run           Start the Go server"
	@echo "  make test          Run automated tests"
	@echo "  make fmt           Format Go code"
	@echo "  make vet           Run static analysis"
	@echo "  make check         Run tests and static analysis"
	@echo "  make help          Show available commands"
	@echo "  make api-lint      Validate the OpenAPI specification"
	@echo "  make docker-build  Build docker image"
	@echo "  make docker-run    Rebuilds docker image and then runs container from built docker image"
	@echo "  make compose-up    Rebuild and start all services in the docker-compose setup"
	@echo "  make compose-down  Stop and remove all services in the docker-compose setup"
	@echo "  make compose-ps    View status of all services in the docker-compose setup"
	@echo "  make compose-logs  View logs of all services in the docker-compose setup"

# Read env and run program
run:
	@set -a; . ./.env; set +a; go run .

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
