package database

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/ogunwoo/server/internal/config"
)

// Connect MySQL 연결 후 *sql.DB 반환
func Connect(cfg *config.Config) (*sql.DB, error) {
	db, err := sql.Open("mysql", cfg.DSN())
	if err != nil {
		return nil, fmt.Errorf("mysql 연결 실패: %w", err)
	}

	db.SetMaxOpenConns(cfg.DBMaxOpen)
	db.SetMaxIdleConns(cfg.DBMaxIdle)
	db.SetConnMaxLifetime(5 * time.Minute)
	db.SetConnMaxIdleTime(2 * time.Minute)

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("mysql ping 실패: %w", err)
	}

	log.Printf("[db] MySQL 연결 성공: %s@%s/%s", cfg.DBUser, cfg.DBHost, cfg.DBName)
	return db, nil
}

// Migrate 테이블 자동 생성 (없으면 생성, 있으면 패스)
func Migrate(db *sql.DB) error {
	queries := []string{
		// users 테이블
		`CREATE TABLE IF NOT EXISTS users (
			id           VARCHAR(36)  NOT NULL PRIMARY KEY,
			email        VARCHAR(255) NOT NULL UNIQUE,
			password_hash VARCHAR(255) NOT NULL,
			role         VARCHAR(20)  NOT NULL DEFAULT 'viewer',
			created_at   DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at   DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`,

		// images 테이블
		`CREATE TABLE IF NOT EXISTS images (
			id            VARCHAR(36)   NOT NULL PRIMARY KEY,
			image_url     VARCHAR(1024) NOT NULL,
			thumbnail_url VARCHAR(1024) NOT NULL,
			description   TEXT,
			tags          JSON,
			category      VARCHAR(100)  NOT NULL DEFAULT '',
			like_count    INT           NOT NULL DEFAULT 0,
			comment_count INT           NOT NULL DEFAULT 0,
			uploaded_by   VARCHAR(36)   NOT NULL,
			created_at    DATETIME      NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at    DATETIME      NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
			INDEX idx_category (category),
			INDEX idx_created_at (created_at DESC),
			INDEX idx_uploaded_by (uploaded_by)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`,

		// image_likes 테이블
		`CREATE TABLE IF NOT EXISTS image_likes (
			image_id   VARCHAR(36) NOT NULL,
			user_id    VARCHAR(36) NOT NULL,
			created_at DATETIME    NOT NULL DEFAULT CURRENT_TIMESTAMP,
			PRIMARY KEY (image_id, user_id),
			INDEX idx_user_id (user_id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`,
	}

	for _, q := range queries {
		if _, err := db.Exec(q); err != nil {
			return fmt.Errorf("마이그레이션 실패: %w\nSQL: %s", err, q[:50])
		}
	}

	log.Println("[db] 마이그레이션 완료")
	return nil
}
