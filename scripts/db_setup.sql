-- ogunwoo 로컬 개발 DB 초기 설정
-- 사용법: mysql -u root -p < scripts/db_setup.sql

CREATE DATABASE IF NOT EXISTS ogunwoo_db
  CHARACTER SET utf8mb4
  COLLATE utf8mb4_unicode_ci;

CREATE USER IF NOT EXISTS 'ogunwoo'@'localhost' IDENTIFIED BY 'ogunwoo_pw';
CREATE USER IF NOT EXISTS 'ogunwoo'@'127.0.0.1' IDENTIFIED BY 'ogunwoo_pw';

GRANT ALL PRIVILEGES ON ogunwoo_db.* TO 'ogunwoo'@'localhost';
GRANT ALL PRIVILEGES ON ogunwoo_db.* TO 'ogunwoo'@'127.0.0.1';

FLUSH PRIVILEGES;

SELECT 'DB 셋업 완료' AS result;
