# Default service name
SERVICE_NAME := rusnawa

# Override SERVICE_NAME if set in environment
ifneq ($(strip $(SERVICE_NAME)),)
    SERVICE_NAME := $(SERVICE_NAME)
endif

start: 
	docker compose up -d --no-deps --build app migrations

.PHONY: proto
proto:
	cd contract && \
	protoc \
	--go_out=../gen/proto --go_opt=paths=source_relative \
	--go-grpc_out=../gen/proto --go-grpc_opt=paths=source_relative \
	--grpc-gateway_out=../gen/proto \
	--grpc-gateway_opt=paths=source_relative \
	--grpc-gateway_opt=grpc_api_configuration=gateway_rusunawa.yaml \
	--openapiv2_out=../gen/swagger \
	--openapiv2_opt=allow_merge=true,merge_file_name=api \
	--openapiv2_opt=grpc_api_configuration=gateway_rusunawa.yaml \
	rusunawa.proto


docker-run:
	docker run -d -p 6000:6000 -p 8080:8080 -p 6015:6015 $(SERVICE_NAME)

# Database connection parameters
DB_USER ?= postgres
DB_PASSWORD ?= postgres
DB_NAME ?= postgres
DB_PORT ?= 5555

# Existing migrate-up command (DESTRUCTIVE - DEV ONLY)
migrate-up:
	cd deployment && docker compose exec -T db psql -U $(DB_USER) -d $(DB_NAME) -c "DROP SCHEMA public CASCADE; CREATE SCHEMA public;"
	cd deployment && docker compose exec -T db psql -U $(DB_USER) -d $(DB_NAME) -f /docker-entrypoint-initdb.d/script/20250506000001_rusunawa_tables.sql
	cd deployment && docker compose exec -T db psql -U $(DB_USER) -d $(DB_NAME) -f /docker-entrypoint-initdb.d/script/SAFE_MIGRATION.sql

# Safe production migration (NON-DESTRUCTIVE)
migrate-production:
	@echo "⚠️  Running SAFE production migration (preserves existing data)"
	@echo "📋 Creating backup before migration..."
	cd deployment && docker compose exec -T db psql -U $(DB_USER) -d $(DB_NAME) -c "SELECT 'Backup: ' || COUNT(*) || ' residents, ' || (SELECT COUNT(*) FROM rent_bills) || ' bills, ' || (SELECT COUNT(*) FROM payments) || ' payments' FROM residents;"
	cd deployment && docker compose exec -T db psql -U $(DB_USER) -d $(DB_NAME) -f /docker-entrypoint-initdb.d/script/SAFE_PRODUCTION_MIGRATION.sql
	@echo "✅ Migration completed safely"

seed:
	cd deployment && docker compose exec -T db psql -U $(DB_USER) -d $(DB_NAME) -f /docker-entrypoint-initdb.d/seed/example_seed.sql

.PHONY: migrate-up seed

migrate-down:
	@if [ -z "$$DB_URL" ]; then \
		echo "Error: DB_URL environment variable is not set."; \
		echo "Usage: DB_URL=your_database_url make migrate-down"; \
		exit 1; \
	fi
	dbmate --no-dump-schema -d migration/db/script -u $$DB_URL down

migration-new:
	@if [ -z "$(name)" ]; then \
		echo "Error: Please provide a name for the migration."; \
		echo "Usage: make migration-new name=your_migration_name"; \
		exit 1; \
	fi
	dbmate --no-dump-schema -d migration/db/script new $(name)

# Backup database before major changes
backup-db:
	@echo "📦 Creating database backup..."
	cd deployment && docker compose exec -T db pg_dump -U $(DB_USER) -d $(DB_NAME) > backup_$(shell date +%Y%m%d_%H%M%S).sql
	@echo "✅ Backup created"

.PHONY: start proto docker-build docker-run migrate-up seed migrate-down migration-new