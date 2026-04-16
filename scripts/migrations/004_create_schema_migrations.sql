-- ============================================================
--  004: schema_migrations 이력 관리 테이블
-- ============================================================
USE ogunwoo_db;

CREATE TABLE IF NOT EXISTS schema_migrations (
    version    VARCHAR(50)  NOT NULL COMMENT '마이그레이션 버전 (파일명)',
    applied_at DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (version)
) ENGINE=InnoDB
  DEFAULT CHARSET=utf8mb4
  COMMENT='마이그레이션 이력';

-- 적용 완료 기록
INSERT IGNORE INTO schema_migrations (version) VALUES
    ('000_create_database'),
    ('001_create_users'),
    ('002_create_images'),
    ('003_create_image_likes'),
    ('004_create_schema_migrations');

SELECT 'schema_migrations 테이블 생성 완료' AS result;
