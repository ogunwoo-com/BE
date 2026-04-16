package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/ogunwoo/server/internal/domain"
	"github.com/ogunwoo/server/internal/middleware"
	"github.com/ogunwoo/server/internal/service"
)

type AuthHandler struct {
	svc *service.AuthService
}

func NewAuthHandler(svc *service.AuthService) *AuthHandler {
	return &AuthHandler{svc: svc}
}

// POST /api/v1/auth/login
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req domain.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.BadRequest(w, "요청 형식이 올바르지 않습니다")
		return
	}

	resp, err := h.svc.Login(&req)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			middleware.Unauthorized(w, err.Error())
			return
		}
		middleware.BadRequest(w, err.Error())
		return
	}

	middleware.OK(w, resp)
}

// POST /api/v1/auth/register
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req domain.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.BadRequest(w, "요청 형식이 올바르지 않습니다")
		return
	}

	resp, err := h.svc.Register(&req)
	if err != nil {
		if errors.Is(err, service.ErrEmailDuplicate) {
			middleware.Conflict(w, err.Error())
			return
		}
		middleware.BadRequest(w, err.Error())
		return
	}

	middleware.Created(w, resp)
}

// GET /api/v1/auth/me  (JWT 필요)
func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	user, err := h.svc.GetMe(userID)
	if err != nil {
		middleware.NotFound(w, err.Error())
		return
	}
	middleware.OK(w, user)
}
