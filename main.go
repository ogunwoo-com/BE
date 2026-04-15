package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"ogunwoo/internal/config"
	"ogunwoo/internal/handler"
	"ogunwoo/internal/middleware"
	"ogunwoo/pkg/auth"
	"ogunwoo/pkg/storage"
)

func main() {
	cfg := config.Load()

	store  := storage.NewStore()
	jwtMgr := auth.NewJWTManager(cfg.JWTSecret, cfg.JWTExpireHours)

	// 기본 관리자 계정
	adminHash, err := auth.HashPassword("admin1234")
	if err != nil {
		log.Fatalf("관리자 비밀번호 해싱 실패: %v", err)
	}
	store.SeedAdmin("admin@ogunwoo.com", adminHash)

	authH  := handler.NewAuthHandler(store, jwtMgr)
	imageH := handler.NewImageHandler(store, cfg.ImageMaxMB)

	mux := http.NewServeMux()

	requireAuth  := middleware.JWTAuth(jwtMgr)
	optionalAuth := middleware.JWTOptional(jwtMgr)

	// 정적 파일
	mux.Handle("/uploads/", http.StripPrefix("/uploads/", http.FileServer(http.Dir("./uploads"))))

	// 헬스체크
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		middleware.JSON(w, http.StatusOK, map[string]string{
			"status": "ok", "time": time.Now().Format(time.RFC3339),
		})
	})

	// Auth
	mux.HandleFunc("/api/v1/auth/login",    authH.Login)
	mux.HandleFunc("/api/v1/auth/register", authH.Register)
	mux.Handle("/api/v1/auth/me", requireAuth(http.HandlerFunc(authH.Me)))

	// Images - 목록 / 업로드
	mux.Handle("/api/v1/images", optionalAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			imageH.List(w, r)
		case http.MethodPost:
			requireAuth(middleware.AdminOnly(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				imageH.Upload(w, r)
			}))).ServeHTTP(w, r)
		default:
			http.NotFound(w, r)
		}
	})))

	// Images - 최신
	mux.Handle("/api/v1/images/latest", optionalAuth(http.HandlerFunc(imageH.Latest)))

	// Images - 단건 / 좋아요
	mux.Handle("/api/v1/images/", optionalAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path  := strings.TrimPrefix(r.URL.Path, "/api/v1/images/")
		parts := strings.Split(strings.Trim(path, "/"), "/")

		if len(parts) == 0 || parts[0] == "" {
			http.NotFound(w, r)
			return
		}
		id := parts[0]

		// POST /api/v1/images/{id}/like
		if len(parts) == 2 && parts[1] == "like" && r.Method == http.MethodPost {
			requireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				imageH.Like(w, r, id)
			})).ServeHTTP(w, r)
			return
		}

		switch r.Method {
		case http.MethodGet:
			imageH.GetOne(w, r, id)
		case http.MethodPut:
			requireAuth(middleware.AdminOnly(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				imageH.Update(w, r, id)
			}))).ServeHTTP(w, r)
		case http.MethodDelete:
			requireAuth(middleware.AdminOnly(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				imageH.Delete(w, r, id)
			}))).ServeHTTP(w, r)
		default:
			http.NotFound(w, r)
		}
	})))

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.Port),
		Handler:      middleware.Logger(middleware.CORS(cfg.CORSOrigins)(mux)),
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 60 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	go func() {
		log.Printf("🚀 오건우닷컴 서버 → http://0.0.0.0:%s", cfg.Port)
		log.Printf("   관리자: admin@ogunwoo.com / admin1234")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("서버 오류: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("강제 종료: %v", err)
	}
	log.Println("✅ 서버 종료")
}