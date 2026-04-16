#!/bin/bash
# ============================================================
#  오건우닷컴 DB 마이그레이션 스크립트
#  사용법: ./scripts/migrate.sh [옵션]
#
#  옵션:
#    (없음)   전체 마이그레이션 실행
#    --seed   마이그레이션 + 시드 데이터 삽입
#    --reset  DB 초기화 후 재생성 (주의: 데이터 삭제)
#    --status 적용된 마이그레이션 목록 확인
# ============================================================

set -e

# ── 환경변수 로드 ─────────────────────────────────────────────
if [ -f .env ]; then
  export $(grep -v '^#' .env | xargs)
fi

DB_HOST="${DB_HOST:-localhost}"
DB_PORT="${DB_PORT:-3306}"
DB_USER="${DB_USER:-ogunwoo}"
DB_PASS="${DB_PASSWORD:-ogunwoo_pw}"
DB_NAME="${DB_NAME:-ogunwoo_db}"

MYSQL_CMD="mysql -h${DB_HOST} -P${DB_PORT} -u${DB_USER} -p${DB_PASS}"
MYSQL_DB_CMD="${MYSQL_CMD} ${DB_NAME}"

MIGRATION_DIR="./scripts/migrations"
SEED_DIR="./scripts/seeds"

# ── 색상 출력 ─────────────────────────────────────────────────
RED='\033[0;31m'; GREEN='\033[0;32m'; YELLOW='\033[1;33m'; NC='\033[0m'
info()    { echo -e "${GREEN}[INFO]${NC} $1"; }
warn()    { echo -e "${YELLOW}[WARN]${NC} $1"; }
error()   { echo -e "${RED}[ERROR]${NC} $1"; exit 1; }

# ── DB 연결 확인 ──────────────────────────────────────────────
check_connection() {
  info "MySQL 연결 확인 중..."
  ${MYSQL_CMD} -e "SELECT 1" > /dev/null 2>&1 \
    || error "MySQL 연결 실패. 서버가 실행 중인지 확인하세요."
  info "MySQL 연결 성공"
}

# ── 마이그레이션 실행 ──────────────────────────────────────────
run_migrations() {
  info "마이그레이션 시작..."

  # DB 생성 (000번 파일은 root로 실행 필요할 수 있음)
  local files=$(ls ${MIGRATION_DIR}/*.sql 2>/dev/null | sort)
  if [ -z "$files" ]; then
    warn "마이그레이션 파일이 없습니다."
    return
  fi

  for file in $files; do
    local version=$(basename "$file" .sql)
    info "적용 중: ${version}"
    ${MYSQL_CMD} < "$file" \
      || error "마이그레이션 실패: ${file}"
    info "완료: ${version}"
  done

  info "✅ 모든 마이그레이션 완료"
}

# ── 시드 실행 ────────────────────────────────────────────────
run_seeds() {
  info "시드 데이터 삽입 시작..."

  # Go 서버로 관리자 계정 해시 생성 후 시드 실행
  # 서버가 이미 실행됐다면 이 단계는 생략 가능
  local files=$(ls ${SEED_DIR}/*.sql 2>/dev/null | sort)
  if [ -z "$files" ]; then
    warn "시드 파일이 없습니다."
    return
  fi

  for file in $files; do
    local name=$(basename "$file")
    info "시드 실행: ${name}"
    ${MYSQL_DB_CMD} < "$file" \
      || warn "시드 실패 (이미 존재할 수 있음): ${file}"
  done

  info "✅ 시드 완료"
}

# ── DB 초기화 ────────────────────────────────────────────────
reset_db() {
  warn "⚠️  DB를 초기화합니다. 모든 데이터가 삭제됩니다!"
  read -p "계속하려면 'yes'를 입력하세요: " confirm
  [ "$confirm" = "yes" ] || { info "취소됨"; exit 0; }

  info "DB 삭제 중..."
  ${MYSQL_CMD} -e "DROP DATABASE IF EXISTS ${DB_NAME};"
  info "DB 재생성 중..."
  run_migrations
  info "✅ DB 초기화 완료"
}

# ── 마이그레이션 상태 확인 ────────────────────────────────────
show_status() {
  info "적용된 마이그레이션:"
  ${MYSQL_DB_CMD} -e \
    "SELECT version, applied_at FROM schema_migrations ORDER BY applied_at;" \
    2>/dev/null || warn "schema_migrations 테이블이 없습니다. 마이그레이션을 먼저 실행하세요."
}

# ── 메인 ─────────────────────────────────────────────────────
check_connection

case "${1}" in
  --seed)
    run_migrations
    run_seeds
    ;;
  --reset)
    reset_db
    ;;
  --status)
    show_status
    ;;
  *)
    run_migrations
    ;;
esac
