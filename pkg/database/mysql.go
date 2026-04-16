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
		return nil, fmt.Errorf("mysql open 실패: %w", err)
	}

	db.SetMaxOpenConns(cfg.DBMaxOpen)
	db.SetMaxIdleConns(cfg.DBMaxIdle)
	db.SetConnMaxLifetime(5 * time.Minute)
	db.SetConnMaxIdleTime(2 * time.Minute)

	// 연결 확인 (최대 10회 재시도)
	for i := 1; i <= 10; i++ {
		if err := db.Ping(); err == nil {
			break
		} else if i == 10 {
			return nil, fmt.Errorf("mysql ping 실패 (10회 시도): %w", err)
		}
		log.Printf("[db] MySQL 연결 대기 중... (%d/10)", i)
		time.Sleep(2 * time.Second)
	}

	log.Printf("[db] ✅ MySQL 연결 성공: %s@%s/%s", cfg.DBUser, cfg.DBHost, cfg.DBName)
	return db, nil
}

// Migrate 테이블 자동 생성 (Go 서버 시작 시 실행)
// 이미 테이블이 있으면 CREATE TABLE IF NOT EXISTS 로 스킵됨
func Migrate(db *sql.DB) error {
	log.Println("[db] 마이그레이션 시작...")

	queries := []struct {
		name string
		sql  string
	}{
		{
			name: "users",
			sql: `CREATE TABLE IF NOT EXISTS users (
				id            VARCHAR(36)   NOT NULL,
				email         VARCHAR(255)  NOT NULL,
				password_hash VARCHAR(255)  NOT NULL,
				role          ENUM('admin','viewer') NOT NULL DEFAULT 'viewer',
				created_at    DATETIME      NOT NULL DEFAULT CURRENT_TIMESTAMP,
				updated_at    DATETIME      NOT NULL DEFAULT CURRENT_TIMESTAMP
				              ON UPDATE CURRENT_TIMESTAMP,
				PRIMARY KEY (id),
				UNIQUE KEY uq_users_email (email),
				INDEX idx_users_role (role)
			) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`,
		},
		{
			name: "images",
			sql: `CREATE TABLE IF NOT EXISTS images (
				id            VARCHAR(36)    NOT NULL,
				image_url     VARCHAR(1024)  NOT NULL,
				thumbnail_url VARCHAR(1024)  NOT NULL,
				description   TEXT,
				tags          JSON,
				category      VARCHAR(100)   NOT NULL DEFAULT '',
				like_count    INT            NOT NULL DEFAULT 0,
				comment_count INT            NOT NULL DEFAULT 0,
				uploaded_by   VARCHAR(36)    NOT NULL,
				created_at    DATETIME       NOT NULL DEFAULT CURRENT_TIMESTAMP,
				updated_at    DATETIME       NOT NULL DEFAULT CURRENT_TIMESTAMP
				              ON UPDATE CURRENT_TIMESTAMP,
				PRIMARY KEY (id),
				INDEX idx_images_category    (category),
				INDEX idx_images_created_at  (created_at DESC),
				INDEX idx_images_like_count  (like_count DESC),
				INDEX idx_images_uploaded_by (uploaded_by)
			) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`,
		},
		{
			name: "image_likes",
			sql: `CREATE TABLE IF NOT EXISTS image_likes (
				image_id   VARCHAR(36) NOT NULL,
				user_id    VARCHAR(36) NOT NULL,
				created_at DATETIME    NOT NULL DEFAULT CURRENT_TIMESTAMP,
				PRIMARY KEY (image_id, user_id),
				INDEX idx_likes_user_id  (user_id),
				INDEX idx_likes_image_id (image_id)
			) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`,
		},
	}

	for _, q := range queries {
		if _, err := db.Exec(q.sql); err != nil {
			return fmt.Errorf("테이블 생성 실패 [%s]: %w", q.name, err)
		}
		log.Printf("[db] ✅ 테이블 준비: %s", q.name)
	}

	log.Println("[db] ✅ 마이그레이션 완료")
	return nil
}
