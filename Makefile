.PHONY: run build migrate-up migrate-down

build:
	go build -o bin/main ./cmd/api/main.go

	
run: build
	./bin/main


build-migration:
	go build -o bin/migrate ./cmd/migrations/main.go


run-migration-up: build-migration
	./bin/migrate up

run-migration-down: build-migration
	,/bin/migrate down


migrate-up:
	go run ./cmd/migrations up


migrate-down:
	go run ./cmd/migrations down
