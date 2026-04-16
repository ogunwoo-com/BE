-- ============================================================
--  오건우닷컴 데이터베이스 초기화
--  실행: mysql -u root -p < 000_create_database.sql
-- ============================================================

-- DB 생성
CREATE DATABASE IF NOT EXISTS ogunwoo_db
  CHARACTER SET utf8mb4
  COLLATE utf8mb4_unicode_ci;

-- 전용 유저 생성 (이미 있으면 무시)
CREATE USER IF NOT EXISTS 'ogunwoo'@'%' IDENTIFIED BY 'ogunwoo_pw';
GRANT ALL PRIVILEGES ON ogunwoo_db.* TO 'ogunwoo'@'%';
FLUSH PRIVILEGES;

SELECT 'DB 및 유저 생성 완료' AS result;
