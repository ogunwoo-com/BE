package domain

import "time"

// ─── 역할 ────────────────────────────────────────────────────
type Role string

const (
	RoleAdmin  Role = "admin"
	RoleViewer Role = "viewer"
)

// ─── User ─────────────────────────────────────────────────────
type User struct {
	ID           string    `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	Role         Role      `json:"role"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// ─── Image ────────────────────────────────────────────────────
type Image struct {
	ID           string    `json:"id"`
	ImageURL     string    `json:"image_url"`
	ThumbnailURL string    `json:"thumbnail_url"`
	Description  string    `json:"description"`
	Tags         []string  `json:"tags"`
	Category     string    `json:"category"`
	LikeCount    int       `json:"like_count"`
	CommentCount int       `json:"comment_count"`
	UploadedBy   string    `json:"uploaded_by"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	// 가상 필드 (DB 비저장)
	IsLiked bool `json:"is_liked"`
}

// ─── Request DTO ──────────────────────────────────────────────
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type RegisterRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     Role   `json:"role"`
}

type CreateImageRequest struct {
	Description string   `json:"description"`
	Tags        []string `json:"tags"`
	Category    string   `json:"category"`
}

type UpdateImageRequest struct {
	Description *string  `json:"description"`
	Tags        []string `json:"tags"`
	Category    *string  `json:"category"`
}

type ImageListParams struct {
	Page     int
	Limit    int
	Category string
	Tag      string
	Sort     string // "latest" | "popular"
}

// ─── Response DTO ─────────────────────────────────────────────
type LoginResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
	User        User   `json:"user"`
}

type ImageListResponse struct {
	Images     []Image `json:"images"`
	Total      int     `json:"total"`
	Page       int     `json:"page"`
	Limit      int     `json:"limit"`
	TotalPages int     `json:"total_pages"`
	HasNext    bool    `json:"has_next"`
}

type LikeResponse struct {
	Liked     bool `json:"liked"`
	LikeCount int  `json:"like_count"`
}

// ─── API 공통 응답 래퍼 ───────────────────────────────────────
type Response struct {
	Success bool   `json:"success"`
	Data    any    `json:"data,omitempty"`
	Message string `json:"message,omitempty"`
}

type ErrorResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// ─── JWT Claims ───────────────────────────────────────────────
type TokenClaims struct {
	UserID string
	Email  string
	Role   Role
}
