package database_test

import (
	"database/sql"
	"fmt"
	"os"
	"testing"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

func dsn() string {
	host := getenv("DB_HOST", "127.0.0.1")
	port := getenv("DB_PORT", "3306")
	user := getenv("DB_USER", "ogunwoo")
	pass := getenv("DB_PASSWORD", "ogunwoo_pw")
	name := getenv("DB_NAME", "ogunwoo_db")
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Asia%%2FSeoul",
		user, pass, host, port, name)
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// TestDBConnection DB 연결 및 Ping 테스트
func TestDBConnection(t *testing.T) {
	db, err := sql.Open("mysql", dsn())
	if err != nil {
		t.Fatalf("sql.Open 실패: %v", err)
	}
	defer db.Close()

	db.SetConnMaxLifetime(5 * time.Second)
	if err := db.Ping(); err != nil {
		t.Fatalf("DB Ping 실패 (DSN: %s): %v\n"+
			"→ 해결 방법:\n"+
			"  1. MySQL이 실행 중인지 확인: brew services list | grep mysql\n"+
			"  2. ogunwoo 유저 생성: mysql -u root -p < scripts/db_setup.sql\n"+
			"  3. .env 파일에 DB_USER / DB_PASSWORD / DB_NAME 설정 확인",
			dsn(), err)
	}
	t.Logf("DB 연결 성공: %s@%s/%s",
		getenv("DB_USER", "ogunwoo"),
		getenv("DB_HOST", "127.0.0.1"),
		getenv("DB_NAME", "ogunwoo_db"))
}

// TestDBTables 필수 테이블 존재 여부 확인
func TestDBTables(t *testing.T) {
	db, err := sql.Open("mysql", dsn())
	if err != nil {
		t.Skipf("DB 연결 불가로 테이블 테스트 스킵: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		t.Skipf("DB Ping 실패로 테이블 테스트 스킵: %v", err)
	}

	tables := []string{"users", "images", "image_likes"}
	for _, table := range tables {
		t.Run(table, func(t *testing.T) {
			var name string
			err := db.QueryRow(
				"SELECT table_name FROM information_schema.tables "+
					"WHERE table_schema = DATABASE() AND table_name = ?", table,
			).Scan(&name)
			if err == sql.ErrNoRows {
				t.Errorf("테이블 없음: %s — Migrate()를 실행하세요", table)
			} else if err != nil {
				t.Errorf("테이블 확인 오류 [%s]: %v", table, err)
			} else {
				t.Logf("테이블 확인: %s ✓", name)
			}
		})
	}
}

// TestDBReadWrite users 테이블 쓰기/읽기/삭제 테스트
func TestDBReadWrite(t *testing.T) {
	db, err := sql.Open("mysql", dsn())
	if err != nil {
		t.Skipf("DB 연결 불가: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		t.Skipf("DB Ping 실패: %v", err)
	}

	// 테이블이 없으면 스킵
	var tbl string
	if err := db.QueryRow("SELECT table_name FROM information_schema.tables "+
		"WHERE table_schema=DATABASE() AND table_name='users'").Scan(&tbl); err != nil {
		t.Skipf("users 테이블 없음, 스킵")
	}

	testID := "test-db-conn-check-id"

	// 정리 (이전 실패 테스트 잔여물)
	db.Exec("DELETE FROM users WHERE id = ?", testID)

	// 삽입
	_, err = db.Exec(
		`INSERT INTO users (id, email, password_hash, role, created_at, updated_at)
		 VALUES (?, ?, ?, 'viewer', NOW(), NOW())`,
		testID, "db_test@ogunwoo.com", "testhash",
	)
	if err != nil {
		t.Fatalf("INSERT 실패: %v", err)
	}

	// 조회
	var email string
	if err := db.QueryRow("SELECT email FROM users WHERE id = ?", testID).Scan(&email); err != nil {
		t.Fatalf("SELECT 실패: %v", err)
	}
	if email != "db_test@ogunwoo.com" {
		t.Errorf("email 불일치: want db_test@ogunwoo.com, got %s", email)
	}

	// 삭제
	if _, err := db.Exec("DELETE FROM users WHERE id = ?", testID); err != nil {
		t.Fatalf("DELETE 실패: %v", err)
	}

	t.Log("DB 읽기/쓰기/삭제 테스트 통과")
}
