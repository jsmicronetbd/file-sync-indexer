.PHONY: run
run:
	go run ./cmd/api/server.go

.PHONY: test
test:
	go test -v ./...

.PHONY: vet
vet:
	go vet ./...

.PHONY: lint
lint:
	golangci-lint run

.PHONY: migrate-up
migrate-up:
	go run ./cmd/goose/main.go up

.PHONY: migrate-down
migrate-down:
	go run ./cmd/goose/main.go down

.PHONY: migrate-new
migrate-new:
	go run ./cmd/goose/main.go create $(NAME) sql
