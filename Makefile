
APP_NAME=backend_bgv

.PHONY: build run dbMigrateBuild dbMigrate test test-integration clean up down status

build:
	@mkdir -p bin
	@go build -o bin/$(APP_NAME) .

run: build
	@./bin/$(APP_NAME)

dbMigrateBuild:
	@mkdir -p bin
	@go build -o bin/db_migrate ./db

dbMigrate: dbMigrateBuild
	@./bin/db_migrate $(filter-out dbMigrate,$(MAKECMDGOALS))

up down status:
	@:

test:
	@go test -v ./...

# Runs every test including the database-backed API tests. TEST_DB_URL must point
# at a disposable database whose name contains "test": all tables are truncated.
test-integration:
	@test -n "$(TEST_DB_URL)" || (echo "TEST_DB_URL is required" && exit 1)
	@TEST_DB_URL="$(TEST_DB_URL)" go test -count=1 -v ./...

clean:
	@rm -rf bin
