// 비밀번호 해시 생성 도구
// 사용법: go run ./scripts/gen_hash/main.go [비밀번호]
// 예시:   go run ./scripts/gen_hash/main.go admin1234
package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "사용법: go run ./scripts/gen_hash/main.go [비밀번호]")
		os.Exit(1)
	}

	plain := os.Args[1]

	// 16바이트 랜덤 salt 생성
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		fmt.Fprintf(os.Stderr, "salt 생성 실패: %v\n", err)
		os.Exit(1)
	}
	saltHex := hex.EncodeToString(salt)

	// SHA-256 해싱
	h := sha256.Sum256([]byte(plain + saltHex))
	hash := fmt.Sprintf("%s$%x", saltHex, h)

	fmt.Printf("비밀번호: %s\n", plain)
	fmt.Printf("해시:     %s\n\n", hash)
	fmt.Printf("SQL 삽입 예시:\n")
	fmt.Printf("UPDATE users SET password_hash = '%s' WHERE email = 'admin@ogunwoo.com';\n", hash)
}
