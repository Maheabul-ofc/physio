.PHONY: build run test clean docker-build docker-run migrate-up migrate-down migrate-status

-include .env
export

APP_NAME = physio-backend
PORT = 8080

build:
	go build -o bin/$(APP_NAME) cmd/api/main.go

run: build
	./bin/$(APP_NAME)

test:
	go test ./...

vet:
	go vet ./...

clean:
	rm -rf bin/

docker-build:
	docker build -t $(APP_NAME) .

docker-run:
	docker run -p $(PORT):$(PORT) --env-file .env $(APP_NAME)

migrate-up:
	goose -dir internal/db/migrations postgres "$(DATABASE_URL)" up

migrate-down:
	goose -dir internal/db/migrations postgres "$(DATABASE_URL)" down

migrate-status:
	goose -dir internal/db/migrations postgres "$(DATABASE_URL)" status
