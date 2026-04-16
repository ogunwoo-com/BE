-- ============================================================
--  시드: 관리자 계정 생성
--  비밀번호: admin1234
--  해시 방식: SHA-256 + salt (Go 서버 auth.HashPassword 동일 방식)
--
--  ※ 실제 해시는 Go 서버 시작 시 자동 생성됩니다.
--     이 파일은 수동 세팅이 필요할 때 사용하세요.
--
--  비밀번호 해시 생성법 (Go):
--    go run ./scripts/gen_hash/main.go admin1234
-- ============================================================
USE ogunwoo_db;

-- 관리자 계정 (없으면 삽입, 있으면 무시)
INSERT IGNORE INTO users (id, email, password_hash, role, created_at, updated_at)
VALUES (
    UUID(),
    'admin@ogunwoo.com',
    -- 아래 해시는 플레이스홀더입니다.
    -- Go 서버 첫 실행 시 자동으로 올바른 해시로 대체됩니다.
    'PLACEHOLDER_RUN_GO_SERVER_TO_SET',
    'admin',
    NOW(),
    NOW()
);

SELECT '관리자 계정 시드 완료 (Go 서버 실행 시 해시 자동 설정)' AS result;
