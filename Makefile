APP=halogold
DATABASE_URL?=postgres://postgres:postgres@localhost:5432/halogold?sslmode=disable

.PHONY: deps verify docs-check run build test test-race test-cover test-mandatory-cover fmt fmt-check vet lint migrate-up migrate-down seed docker-up docker-down clean

deps:
	go mod tidy
	go mod verify

verify: fmt-check docs-check vet test-race build

docs-check:
	GO111MODULE=off go run ./tools/doccheck/main.go .

run:
	go run ./cmd/api serve

build:
	mkdir -p bin
	go build -trimpath -o bin/$(APP) ./cmd/api

test:
	go test ./...

test-race:
	go test -race ./...

test-cover:
	go test ./... -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html

test-mandatory-cover:
	go test ./internal/application/usecase -coverprofile=coverage-usecase.out
	go tool cover -func=coverage-usecase.out | awk '/^total:/ { gsub("%", "", $$3); if ($$3 + 0 < 80) exit 1 }'

fmt:
	gofmt -w $$(find . -name '*.go' -not -path './vendor/*')

fmt-check:
	test -z "$$(gofmt -l .)"

vet:
	go vet ./...

lint:
	golangci-lint run

migrate-up:
	DATABASE_URL="$(DATABASE_URL)" go run ./cmd/api migrate up

migrate-down:
	DATABASE_URL="$(DATABASE_URL)" go run ./cmd/api migrate down 1

seed:
	DATABASE_URL="$(DATABASE_URL)" go run ./cmd/api seed

docker-up:
	docker compose up --build

docker-down:
	docker compose down -v

clean:
	rm -rf bin coverage.out coverage.html
