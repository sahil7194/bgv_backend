
APP_NAME=backend_bgv

.PHONY: build run dbMigrateBuild dbMigrate migrateUp migrateDown migrateStatus migrateForce dbSeed dbSeedMaster test test-integration clean up down status

build:
	@mkdir -p bin
	@go build -o bin/$(APP_NAME) .

run: build
	@./bin/$(APP_NAME)

dbMigrateBuild:
	@mkdir -p bin
	@go build -o bin/db_migrate ./db

# Usage: make dbMigrate up | make dbMigrate down | make dbMigrate status
dbMigrate: dbMigrateBuild
	@./bin/db_migrate $(filter-out dbMigrate,$(MAKECMDGOALS))

migrateUp: dbMigrateBuild
	@./bin/db_migrate up

migrateDown: dbMigrateBuild
	@./bin/db_migrate down

migrateStatus: dbMigrateBuild
	@./bin/db_migrate status

# After a failed migration (status shows dirty: true): make migrateForce v=<last good version>
migrateForce: dbMigrateBuild
	@test -n "$(v)" || (echo "usage: make migrateForce v=<version>" && exit 1)
	@./bin/db_migrate force $(v)

# Creates or updates master data (countries, India states/districts/talukas, lookup
# types, verification statuses, teams/levels) and 5 test users (password: Password@123).
# Safe to re-run.
dbSeed:
	@go run ./db/seeder

# Master data only, no test users: safe on staging and production.
#   DB_URL='<database url>' make dbSeedMaster
dbSeedMaster:
	@go run ./db/seeder -master-only

# These are only arguments for dbMigrate. On their own (`make up`) they used to
# do nothing silently; now they point at the right command.
up down status:
	@if [ -z "$(filter dbMigrate,$(MAKECMDGOALS))" ]; then echo "use: make dbMigrate $@"; exit 1; fi

test:
	@go test -v ./...

# Runs every test including the database-backed API tests. TEST_DB_URL must point
# at a disposable database whose name contains "test": all tables are truncated.
test-integration:
	@test -n "$(TEST_DB_URL)" || (echo "TEST_DB_URL is required" && exit 1)
	@TEST_DB_URL="$(TEST_DB_URL)" go test -count=1 -v ./...

clean:
	@rm -rf bin
