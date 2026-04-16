.PHONY: build run dev test \
        docker-up docker-down docker-logs mysql-cli \
        migrate migrate-seed migrate-reset migrate-status \
        health login images

# ── 빌드 / 실행 ────────────────────────────────────────────────
build:
	@echo "📦 빌드 중..."
	go build -o ./bin/server ./cmd/server

run: build
	./bin/server

dev:
	@which air > /dev/null || go install github.com/cosmtrek/air@latest
	air

# ── 테스트 ─────────────────────────────────────────────────────
test:
	go test ./... -v -count=1

# ── Docker ─────────────────────────────────────────────────────
docker-up:
	@echo "🐳 MySQL + 서버 시작..."
	docker compose up -d --build
	@echo "⏳ MySQL 준비 대기 중..."
	@sleep 5
	@echo "✅ 완료! http://localhost:8080/health"

docker-down:
	docker compose down

docker-logs:
	docker compose logs -f server

mysql-cli:
	docker compose exec mysql mysql -u ogunwoo -pogunwoo_pw ogunwoo_db

# ── DB 마이그레이션 ────────────────────────────────────────────
migrate:
	@echo "🗄️  마이그레이션 실행..."
	@bash ./scripts/migrate.sh

migrate-seed:
	@echo "🌱 마이그레이션 + 시드 실행..."
	@bash ./scripts/migrate.sh --seed

migrate-reset:
	@echo "⚠️  DB 초기화..."
	@bash ./scripts/migrate.sh --reset

migrate-status:
	@bash ./scripts/migrate.sh --status

# ── 비밀번호 해시 생성 ─────────────────────────────────────────
gen-hash:
	@read -p "비밀번호: " pw; \
	 go run ./scripts/gen_hash/main.go $$pw

# ── API 테스트 ─────────────────────────────────────────────────
BASE=http://localhost:8080

health:
	@curl -s $(BASE)/health | python3 -m json.tool

login:
	@curl -s -X POST $(BASE)/api/v1/auth/login \
	  -H "Content-Type: application/json" \
	  -d '{"email":"admin@ogunwoo.com","password":"admin1234"}' \
	  | python3 -m json.tool

images:
	@curl -s "$(BASE)/api/v1/images?page=1&limit=5" \
	  | python3 -m json.tool

latest:
	@curl -s "$(BASE)/api/v1/images/latest?limit=3" \
	  | python3 -m json.tool

# ── 정리 ───────────────────────────────────────────────────────
clean:
	rm -rf ./bin coverage.out
	docker compose down -v
