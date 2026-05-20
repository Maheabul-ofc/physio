.PHONY: build run test clean docker-build docker-run

APP_NAME = physio-backend
PORT = 8080

build:
	go build -o bin/$(APP_NAME) cmd/server/main.go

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
