-- ============================================================
--  003: image_likes 테이블 생성
-- ============================================================
USE ogunwoo_db;

CREATE TABLE IF NOT EXISTS image_likes (
    image_id   VARCHAR(36) NOT NULL COMMENT 'images.id FK',
    user_id    VARCHAR(36) NOT NULL COMMENT 'users.id FK',
    created_at DATETIME    NOT NULL DEFAULT CURRENT_TIMESTAMP,

    PRIMARY KEY (image_id, user_id),
    INDEX idx_likes_user_id  (user_id),
    INDEX idx_likes_image_id (image_id),

    CONSTRAINT fk_likes_image
        FOREIGN KEY (image_id) REFERENCES images(id)
        ON DELETE CASCADE
        ON UPDATE CASCADE,

    CONSTRAINT fk_likes_user
        FOREIGN KEY (user_id) REFERENCES users(id)
        ON DELETE CASCADE
        ON UPDATE CASCADE
) ENGINE=InnoDB
  DEFAULT CHARSET=utf8mb4
  COLLATE=utf8mb4_unicode_ci
  COMMENT='이미지 좋아요 (유저당 1회)';

SELECT 'image_likes 테이블 생성 완료' AS result;
