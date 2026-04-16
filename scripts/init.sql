-- 오건우닷컴 DB 초기화
-- docker-compose 첫 실행 시 자동 실행됨

CREATE DATABASE IF NOT EXISTS ogunwoo_db
  CHARACTER SET utf8mb4
  COLLATE utf8mb4_unicode_ci;

USE ogunwoo_db;

-- 테이블은 Go 서버의 AutoMigrate에서 생성됨
-- 여기서는 추가 설정만

SET GLOBAL max_allowed_packet = 67108864; -- 64MB
SET GLOBAL innodb_buffer_pool_size = 134217728; -- 128MB
