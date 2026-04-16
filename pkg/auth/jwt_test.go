package auth_test

import (
	"testing"

	"github.com/ogunwoo/server/internal/domain"
	"github.com/ogunwoo/server/pkg/auth"
)

// ─── HashPassword / CheckPassword ─────────────────────────────

func TestHashPassword_ReturnsNonEmpty(t *testing.T) {
	hash, err := auth.HashPassword("mypassword")
	if err != nil {
		t.Fatalf("HashPassword error: %v", err)
	}
	if hash == "" {
		t.Error("expected non-empty hash")
	}
}

func TestCheckPassword_Correct(t *testing.T) {
	hash, _ := auth.HashPassword("correct")
	if !auth.CheckPassword("correct", hash) {
		t.Error("CheckPassword: correct password should return true")
	}
}

func TestCheckPassword_Wrong(t *testing.T) {
	hash, _ := auth.HashPassword("correct")
	if auth.CheckPassword("wrong", hash) {
		t.Error("CheckPassword: wrong password should return false")
	}
}

func TestCheckPassword_InvalidStoredFormats(t *testing.T) {
	cases := []struct {
		name   string
		stored string
	}{
		{"empty", ""},
		{"too short", "short"},
		{"no dollar sign at index 32", "aaaabbbbccccddddaaaabbbbccccdddd"}, // 32 chars, no $
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if auth.CheckPassword("anything", tc.stored) {
				t.Errorf("expected false for stored=%q", tc.stored)
			}
		})
	}
}

func TestHashPassword_UniqueEachTime(t *testing.T) {
	h1, _ := auth.HashPassword("same")
	h2, _ := auth.HashPassword("same")
	if h1 == h2 {
		t.Error("expected different hashes due to random salt")
	}
}

// ─── JWTManager ───────────────────────────────────────────────

func newTestManager() *auth.JWTManager {
	return auth.NewJWTManager("test-secret-key-32bytes!!", 24)
}

func testUser() *domain.User {
	return &domain.User{
		ID:    "user-abc-123",
		Email: "test@ogunwoo.com",
		Role:  domain.RoleViewer,
	}
}

func TestJWTManager_GenerateAndValidate(t *testing.T) {
	mgr := newTestManager()
	token, err := mgr.Generate(testUser())
	if err != nil {
		t.Fatalf("Generate error: %v", err)
	}
	if token == "" {
		t.Fatal("expected non-empty token")
	}

	claims, err := mgr.Validate(token)
	if err != nil {
		t.Fatalf("Validate error: %v", err)
	}
	if claims.UserID != "user-abc-123" {
		t.Errorf("UserID: want %q got %q", "user-abc-123", claims.UserID)
	}
	if claims.Email != "test@ogunwoo.com" {
		t.Errorf("Email: want %q got %q", "test@ogunwoo.com", claims.Email)
	}
	if claims.Role != domain.RoleViewer {
		t.Errorf("Role: want %q got %q", domain.RoleViewer, claims.Role)
	}
}

func TestJWTManager_Validate_GarbageToken(t *testing.T) {
	mgr := newTestManager()
	_, err := mgr.Validate("not.a.jwt")
	if err == nil {
		t.Error("expected error for garbage token")
	}
}

func TestJWTManager_Validate_WrongSecret(t *testing.T) {
	mgr1 := auth.NewJWTManager("secret-A", 24)
	mgr2 := auth.NewJWTManager("secret-B", 24)

	token, _ := mgr1.Generate(testUser())
	_, err := mgr2.Validate(token)
	if err == nil {
		t.Error("expected error when validating with wrong secret")
	}
}

func TestJWTManager_ExpireSeconds(t *testing.T) {
	mgr := auth.NewJWTManager("s", 2)
	if got := mgr.ExpireSeconds(); got != 7200 {
		t.Errorf("ExpireSeconds: want 7200 got %d", got)
	}
}

func TestJWTManager_AdminRole(t *testing.T) {
	mgr := newTestManager()
	user := &domain.User{ID: "admin-1", Email: "admin@ogunwoo.com", Role: domain.RoleAdmin}
	token, _ := mgr.Generate(user)

	claims, err := mgr.Validate(token)
	if err != nil {
		t.Fatalf("Validate error: %v", err)
	}
	if claims.Role != domain.RoleAdmin {
		t.Errorf("Role: want admin got %q", claims.Role)
	}
}
