.PHONY: run build test test-integration test-cover docker-up docker-down docker-logs fmt vet tidy

run:
	go run ./cmd/api

build:
	go build -o bin/api ./cmd/api

test:
	go test ./internal/... -cover

test-cover:
	go test ./internal/... -coverprofile=coverage.out
	go tool cover -func=coverage.out

test-integration:
	go test ./tests/integration/... -v

docker-up:
	docker compose up --build -d

docker-down:
	docker compose down -v

docker-logs:
	docker compose logs -f api

fmt:
	gofmt -w .

vet:
	go vet ./...

tidy:
	go mod tidy
