MIGRATIONS_DIR := db/migrations

.PHONY: migrate-create migrate-up migrate-down seed test run-web run-worker run-all

# Membuat file migration SQL baru
migrate-create:
	@if [ -z "$(name)" ]; then \
		echo "Error: Parameter 'name' wajib diisi. Contoh: make migrate-create name=create_table_users"; \
		exit 1; \
	fi
	go run cmd/migrate/main.go -action=create -name=$(name)

# Menjalankan migrasi lewat Go Runner (membaca config.json via Viper)
migrate-up:
	go run cmd/migrate/main.go -action=up

migrate-down:
	go run cmd/migrate/main.go -action=down

seed:
	go run cmd/seed/main.go

test:
	go test -v ./test/...

run-web:
	go run cmd/web/main.go

run-worker:
	go run cmd/worker/main.go

run-all:
	@make -j 2 run-web run-worker