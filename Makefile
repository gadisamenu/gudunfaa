# Local development. Postgres runs in Docker; Go and the web app run on the host.
DATABASE_URL ?= postgres://hambaa:hambaa@localhost:5432/hambaa?sslmode=disable
TEST_DATABASE_URL ?= postgres://hambaa:hambaa@localhost:5432/hambaa_test?sslmode=disable
export DATABASE_URL

.PHONY: db migrate api worker web test check sqlc up down

db:            ## start Postgres
	docker compose up -d postgres

migrate: db    ## apply database migrations
	cd backend && go run ./cmd/ctl migrate

api:           ## run the API on :8080
	cd backend && go run ./cmd/api

worker:        ## run the background worker
	cd backend && go run ./cmd/worker

web:           ## run the web app on :5173
	cd web && API_URL=http://localhost:8080 npm run dev

sqlc:          ## regenerate database code after changing queries/ or migrations/
	cd backend && docker run --rm -u $$(id -u):$$(id -g) -v "$$PWD":/src -w /src sqlc/sqlc generate

test:          ## run all backend tests (integration tests use the _test database)
	cd backend && HAMBAA_TEST_DATABASE_URL=$(TEST_DATABASE_URL) go test ./...

check: test    ## run tests plus vet and type checks
	cd backend && go vet ./...
	cd web && npm run check

up:            ## run everything in containers on :3000
	docker compose --profile app up --build

down:
	docker compose --profile app down
