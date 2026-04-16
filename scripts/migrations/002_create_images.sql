-- ============================================================
--  002: images 테이블 생성
-- ============================================================
USE ogunwoo_db;

CREATE TABLE IF NOT EXISTS images (
    id            VARCHAR(36)    NOT NULL
                    COMMENT 'UUID PK',
    image_url     VARCHAR(1024)  NOT NULL
                    COMMENT '원본 이미지 URL (S3 or 로컬)',
    thumbnail_url VARCHAR(1024)  NOT NULL
                    COMMENT '썸네일 URL',
    description   TEXT
                    COMMENT '이미지 설명',
    tags          JSON
                    COMMENT '태그 배열 예: ["#오건우","#해병대"]',
    category      VARCHAR(100)   NOT NULL DEFAULT ''
                    COMMENT '카테고리: 공식 화보, 이벤트, 팬미팅, 비하인드',
    like_count    INT            NOT NULL DEFAULT 0
                    COMMENT '좋아요 수 (캐시)',
    comment_count INT            NOT NULL DEFAULT 0
                    COMMENT '댓글 수 (캐시)',
    uploaded_by   VARCHAR(36)    NOT NULL
                    COMMENT 'users.id FK',
    created_at    DATETIME       NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at    DATETIME       NOT NULL DEFAULT CURRENT_TIMESTAMP
                    ON UPDATE CURRENT_TIMESTAMP,

    PRIMARY KEY (id),
    INDEX idx_images_category   (category),
    INDEX idx_images_created_at (created_at DESC),
    INDEX idx_images_like_count (like_count DESC),
    INDEX idx_images_uploaded_by (uploaded_by),

    CONSTRAINT fk_images_user
        FOREIGN KEY (uploaded_by) REFERENCES users(id)
        ON DELETE RESTRICT
        ON UPDATE CASCADE
) ENGINE=InnoDB
  DEFAULT CHARSET=utf8mb4
  COLLATE=utf8mb4_unicode_ci
  COMMENT='이미지 아카이브';

SELECT 'images 테이블 생성 완료' AS result;
