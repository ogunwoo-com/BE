-- ============================================================
--  001: users 테이블 생성
-- ============================================================
USE ogunwoo_db;

CREATE TABLE IF NOT EXISTS users (
    id            VARCHAR(36)   NOT NULL
                    COMMENT 'UUID PK',
    email         VARCHAR(255)  NOT NULL
                    COMMENT '로그인 이메일',
    password_hash VARCHAR(255)  NOT NULL
                    COMMENT 'SHA-256+salt 해시',
    role          ENUM('admin','viewer') NOT NULL DEFAULT 'viewer'
                    COMMENT '권한: admin=관리자, viewer=일반',
    created_at    DATETIME      NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at    DATETIME      NOT NULL DEFAULT CURRENT_TIMESTAMP
                    ON UPDATE CURRENT_TIMESTAMP,

    PRIMARY KEY (id),
    UNIQUE  KEY uq_users_email (email),
    INDEX   idx_users_role    (role)
) ENGINE=InnoDB
  DEFAULT CHARSET=utf8mb4
  COLLATE=utf8mb4_unicode_ci
  COMMENT='서비스 유저 (관리자 + 일반 뷰어)';

SELECT 'users 테이블 생성 완료' AS result;
