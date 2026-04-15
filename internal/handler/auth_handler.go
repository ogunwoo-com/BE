package handler

import (
	"encoding/json"
	"net/http"
	"strings"

	"ogunwoo/domain"
	"ogunwoo/internal/middleware"
	"ogunwoo/pkg/auth"
	"ogunwoo/pkg/storage"
)

type AuthHandler struct {
	store  *storage.Store
	jwtMgr *auth.JWTManager
}

func NewAuthHandler(store *storage.Store, jwtMgr *auth.JWTManager) *AuthHandler {
	return &AuthHandler{store: store, jwtMgr: jwtMgr}
}

// POST /api/v1/auth/login
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		middleware.BadRequest(w, "POST만 허용합니다")
		return
	}

	var req domain.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.BadRequest(w, "요청 형식이 올바르지 않습니다")
		return
	}
	req.Email = strings.TrimSpace(strings.ToLower(req.Email))
	if req.Email == "" || req.Password == "" {
		middleware.BadRequest(w, "이메일과 비밀번호를 입력하세요")
		return
	}

	user, err := h.store.GetUserByEmail(req.Email)
	if err != nil {
		middleware.JSON(w, http.StatusUnauthorized, domain.ErrorResponse{
			Code:    "INVALID_CREDENTIALS",
			Message: "이메일 또는 비밀번호가 올바르지 않습니다",
		})
		return
	}

	if !auth.CheckPassword(req.Password, user.PasswordHash) {
		middleware.JSON(w, http.StatusUnauthorized, domain.ErrorResponse{
			Code:    "INVALID_CREDENTIALS",
			Message: "이메일 또는 비밀번호가 올바르지 않습니다",
		})
		return
	}

	token, err := h.jwtMgr.Generate(user)
	if err != nil {
		middleware.InternalError(w, "토큰 발급 실패")
		return
	}

	middleware.OK(w, domain.LoginResponse{
		AccessToken: token,
		User:        *user,
	})
}

// POST /api/v1/auth/register  (관리자 계정 생성용)
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		middleware.BadRequest(w, "POST만 허용합니다")
		return
	}

	var req domain.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.BadRequest(w, "요청 형식이 올바르지 않습니다")
		return
	}
	req.Email = strings.TrimSpace(strings.ToLower(req.Email))
	if req.Email == "" || len(req.Password) < 6 {
		middleware.BadRequest(w, "이메일과 6자 이상 비밀번호를 입력하세요")
		return
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		middleware.InternalError(w, "비밀번호 처리 실패")
		return
	}
	user := &domain.User{
		Email:        req.Email,
		PasswordHash: hash,
		Role:         domain.RoleAdmin,
	}

	if err := h.store.CreateUser(user); err != nil {
		middleware.BadRequest(w, "이미 사용 중인 이메일입니다")
		return
	}

	token, _ := h.jwtMgr.Generate(user)
	middleware.Created(w, domain.LoginResponse{
		AccessToken: token,
		User:        *user,
	})
}

// GET /api/v1/auth/me
func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	user, err := h.store.GetUserByID(userID)
	if err != nil {
		middleware.NotFound(w, "사용자를 찾을 수 없습니다")
		return
	}
	middleware.OK(w, user)
}