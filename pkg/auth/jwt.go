package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	gojwt "github.com/golang-jwt/jwt/v5"
	"github.com/ogunwoo/server/internal/domain"
)

var (
	ErrExpired = errors.New("토큰이 만료되었습니다")
	ErrInvalid = errors.New("유효하지 않은 토큰입니다")
)

type jwtClaims struct {
	UserID string      `json:"uid"`
	Email  string      `json:"email"`
	Role   domain.Role `json:"role"`
	gojwt.RegisteredClaims
}

type JWTManager struct {
	secret      []byte
	expireHours int
}

func NewJWTManager(secret string, expireHours int) *JWTManager {
	return &JWTManager{secret: []byte(secret), expireHours: expireHours}
}

func (m *JWTManager) Generate(user *domain.User) (string, error) {
	c := jwtClaims{
		UserID: user.ID,
		Email:  user.Email,
		Role:   user.Role,
		RegisteredClaims: gojwt.RegisteredClaims{
			IssuedAt:  gojwt.NewNumericDate(time.Now()),
			ExpiresAt: gojwt.NewNumericDate(time.Now().Add(time.Duration(m.expireHours) * time.Hour)),
			Issuer:    "ogunwoo.com",
		},
	}
	return gojwt.NewWithClaims(gojwt.SigningMethodHS256, c).SignedString(m.secret)
}

func (m *JWTManager) Validate(tokenStr string) (*domain.TokenClaims, error) {
	token, err := gojwt.ParseWithClaims(tokenStr, &jwtClaims{}, func(t *gojwt.Token) (any, error) {
		if _, ok := t.Method.(*gojwt.SigningMethodHMAC); !ok {
			return nil, ErrInvalid
		}
		return m.secret, nil
	})
	if err != nil {
		if errors.Is(err, gojwt.ErrTokenExpired) {
			return nil, ErrExpired
		}
		return nil, ErrInvalid
	}
	c, ok := token.Claims.(*jwtClaims)
	if !ok || !token.Valid {
		return nil, ErrInvalid
	}
	return &domain.TokenClaims{UserID: c.UserID, Email: c.Email, Role: c.Role}, nil
}

// ─── 비밀번호 해싱 (SHA-256 + 랜덤 salt) ─────────────────────
// 프로덕션: golang.org/x/crypto bcrypt 권장 (네트워크 허용 시)

func HashPassword(plain string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	saltHex := hex.EncodeToString(salt)
	hash := sha256sum(plain + saltHex)
	return fmt.Sprintf("%s$%s", saltHex, hash), nil
}

func CheckPassword(plain, stored string) bool {
	if len(stored) < 33 || stored[32] != '$' {
		return false
	}
	saltHex := stored[:32]
	expected := sha256sum(plain + saltHex)
	return stored[33:] == expected
}

func sha256sum(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

// ExpireSeconds 토큰 만료 시간(초) 반환
func (m *JWTManager) ExpireSeconds() int {
	return m.expireHours * 3600
}
