.PHONY: run test migrate
DB ?= postgres://postgres:postgres@localhost:5432/marketplace?sslmode=disable

run:
	go run ./cmd

test:
	go test ./... -race

migrate:
	migrate -database "$(DB)" -path migrations up
