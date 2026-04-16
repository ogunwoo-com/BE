.PHONY: build run dev test docker-up docker-down logs clean

# ── 빌드 / 실행 ────────────────────────────────────────────────
build:
	@echo "📦 빌드 중..."
	go build -o ./bin/server ./cmd/server
	@echo "✅ 빌드 완료: ./bin/server"

run: build
	@echo "▶️  서버 실행..."
	./bin/server

dev:
	@echo "🔄 개발 모드 (air hot-reload)..."
	@which air > /dev/null || go install github.com/cosmtrek/air@latest
	air

# ── 테스트 ─────────────────────────────────────────────────────
test:
	go test ./... -v -count=1

test-cover:
	go test ./... -coverprofile=coverage.out
	go tool cover -html=coverage.out

# ── Docker ─────────────────────────────────────────────────────
docker-up:
	@echo "🐳 Docker 시작 (MySQL + Server)..."
	docker compose up -d --build

docker-down:
	docker compose down

logs:
	docker compose logs -f server

mysql-cli:
	docker compose exec mysql mysql -u ogunwoo -pogunwoo_pw ogunwoo_db

# ── 의존성 ─────────────────────────────────────────────────────
tidy:
	GONOSUMDB="*" GOPROXY="https://proxy.golang.org|direct" go mod tidy

# ── API 테스트 (curl) ───────────────────────────────────────────
BASE_URL=http://localhost:8080

health:
	@curl -s $(BASE_URL)/health | python3 -m json.tool

login:
	@curl -s -X POST $(BASE_URL)/api/v1/auth/login \
	  -H "Content-Type: application/json" \
	  -d '{"email":"admin@ogunwoo.com","password":"admin1234"}' \
	  | python3 -m json.tool

images:
	@curl -s "$(BASE_URL)/api/v1/images?page=1&limit=5" | python3 -m json.tool

latest:
	@curl -s "$(BASE_URL)/api/v1/images/latest?limit=3" | python3 -m json.tool

# ── 정리 ───────────────────────────────────────────────────────
clean:
	rm -rf ./bin ./uploads coverage.out
	docker compose down -v
