package middleware

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"ogunwoo/domain"
	"ogunwoo/pkg/auth"
)

type ctxKey string

const (
	CtxUserID     ctxKey = "user_id"
	CtxUserClaims ctxKey = "user_claims"
)

func Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rw := &responseWriter{ResponseWriter: w, status: 200}
		next.ServeHTTP(rw, r)
		log.Printf("[%s] %s %d %s", r.Method, r.URL.Path, rw.status, time.Since(start).Round(time.Millisecond))
	})
}

type responseWriter struct {
	http.ResponseWriter
	status int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.status = code
	rw.ResponseWriter.WriteHeader(code)
}

func CORS(origins []string) func(http.Handler) http.Handler {
	allowAll := len(origins) == 1 && origins[0] == "*"
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			if allowAll {
				w.Header().Set("Access-Control-Allow-Origin", "*")
			} else {
				for _, o := range origins {
					if strings.TrimSpace(o) == origin {
						w.Header().Set("Access-Control-Allow-Origin", origin)
						w.Header().Set("Vary", "Origin")
						break
					}
				}
			}
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			w.Header().Set("Access-Control-Max-Age", "86400")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func JWTAuth(jwtMgr *auth.JWTManager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, err := extractClaims(r, jwtMgr)
			if err != nil {
				JSON(w, http.StatusUnauthorized, domain.ErrorResponse{Code: "UNAUTHORIZED", Message: "인증이 필요합니다"})
				return
			}
			ctx := context.WithValue(r.Context(), CtxUserID, claims.UserID)
			ctx = context.WithValue(ctx, CtxUserClaims, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func JWTOptional(jwtMgr *auth.JWTManager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if claims, err := extractClaims(r, jwtMgr); err == nil {
				ctx := context.WithValue(r.Context(), CtxUserID, claims.UserID)
				ctx = context.WithValue(ctx, CtxUserClaims, claims)
				r = r.WithContext(ctx)
			}
			next.ServeHTTP(w, r)
		})
	}
}

func AdminOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims := GetClaims(r)
		if claims == nil || claims.Role != domain.RoleAdmin {
			JSON(w, http.StatusForbidden, domain.ErrorResponse{Code: "FORBIDDEN", Message: "관리자 권한이 필요합니다"})
			return
		}
		next.ServeHTTP(w, r)
	})
}

func JSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func OK(w http.ResponseWriter, data any)      { JSON(w, http.StatusOK, domain.Response{Success: true, Data: data}) }
func Created(w http.ResponseWriter, data any) { JSON(w, http.StatusCreated, domain.Response{Success: true, Data: data}) }
func BadRequest(w http.ResponseWriter, msg string) { JSON(w, http.StatusBadRequest, domain.ErrorResponse{Code: "BAD_REQUEST", Message: msg}) }
func NotFound(w http.ResponseWriter, msg string)   { JSON(w, http.StatusNotFound, domain.ErrorResponse{Code: "NOT_FOUND", Message: msg}) }
func InternalError(w http.ResponseWriter, msg string) { JSON(w, http.StatusInternalServerError, domain.ErrorResponse{Code: "INTERNAL_ERROR", Message: msg}) }

func GetUserID(r *http.Request) string {
	v, _ := r.Context().Value(CtxUserID).(string)
	return v
}

func GetClaims(r *http.Request) *domain.TokenClaims {
	v, _ := r.Context().Value(CtxUserClaims).(*domain.TokenClaims)
	return v
}

func extractClaims(r *http.Request, mgr *auth.JWTManager) (*domain.TokenClaims, error) {
	h := r.Header.Get("Authorization")
	if h == "" {
		return nil, auth.ErrInvalid
	}
	parts := strings.SplitN(h, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return nil, auth.ErrInvalid
	}
	return mgr.Validate(parts[1])
}