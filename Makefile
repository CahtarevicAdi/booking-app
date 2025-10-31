APP=booking
MAIN=./cmd/server
PKG=./...

.PHONY: all build run test tidy fmt vet docker-build up down logs

all: build

build:
	go build -o bin/$(APP) $(MAIN)

run:
	go run $(MAIN)

test:
	go test $(PKG)

tidy:
	go mod tidy

fmt:
	go fmt $(PKG)

vet:
	go vet $(PKG)

docker-build:
	docker compose build --no-cache

up:
	docker compose up -d

down:
	docker compose down

logs:
	docker compose logs -f booking
