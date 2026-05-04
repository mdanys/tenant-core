APP_NAME=tenantcore

.PHONY: run-api run-worker test fmt vet docker-up docker-down migrate-up migrate-down sqlc

run-api:
	go run ./cmd/api

run-worker:
	go run ./cmd/worker

test:
	go test ./...

fmt:
	gofmt -w .

vet:
	go vet ./...

docker-up:
	docker compose up --build

docker-down:
	docker compose down

migrate-up:
	docker compose run --rm migrate

migrate-down:
	docker run --rm -v $(CURDIR)/db/migrations:/migrations --network host migrate/migrate:v4.18.2 -path /migrations -database "mysql://tenantcore:tenantcore@tcp(localhost:3306)/tenantcore" down 1

sqlc:
	sqlc generate
