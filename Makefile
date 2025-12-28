build:
	@go build -o bin/ecom cmd/main.go

run: build
	@./bin/ecom

run-dev: build
	@ENV_PATH=".env.development" ./bin/ecom

test:
	@ENV_PATH=".env.test" go test -v -count=1 ./...

go-migration:
	@go run cmd/create-migration/main.go $(filter-out $@,$(MAKECMDGOALS))

migration:
	@migration create -ext sql -dir cmd/migrate/migrations $(filter-out $@,$(MAKECMDGOALS))

migrate-up:
	@go run cmd/migrate/main.go up

migrate-down:
	@go run cmd/migrate/main.go down
