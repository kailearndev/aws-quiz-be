-include .env
export

db:        ## Bật Postgres local (tự import db/*.sql lần đầu)
	docker compose up -d db
run:       ## Chạy Go API ở :8080
	go run ./cmd/server
reset-db:  ## Xóa data và import lại từ đầu
	docker compose down -v && docker compose up -d db
migrate:   ## Chạy migration users/lộ trình lên DATABASE_URL (vd Neon)
	psql "$(DATABASE_URL)" -v ON_ERROR_STOP=1 -f db/002_users.sql

.PHONY: db run reset-db migrate
