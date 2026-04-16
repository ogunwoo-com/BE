package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"

	"github.com/ogunwoo/server/internal/config"
	"github.com/ogunwoo/server/internal/domain"
	"github.com/ogunwoo/server/internal/handler"
	"github.com/ogunwoo/server/internal/middleware"
	"github.com/ogunwoo/server/internal/repository"
	"github.com/ogunwoo/server/internal/service"
	"github.com/ogunwoo/server/pkg/auth"
	"github.com/ogunwoo/server/pkg/database"
)

func main() {
	// ── 1. 설정 로드 ────────────────────────────────────────
	cfg := config.Load()

	// ── 2. MySQL 연결 + 마이그레이션 ─────────────────────────
	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("[main] DB 연결 실패: %v", err)
	}
	defer db.Close()

	if err := database.Migrate(db); err != nil {
		log.Fatalf("[main] 마이그레이션 실패: %v", err)
	}

	// ── 3. 의존성 조립 (DI) ──────────────────────────────────
	jwtMgr    := auth.NewJWTManager(cfg.JWTSecret, cfg.JWTExpireHours)
	userRepo  := repository.NewUserRepository(db)
	imageRepo := repository.NewImageRepository(db)

	baseURL := fmt.Sprintf("http://localhost:%s", cfg.Port)
	authSvc  := service.NewAuthService(userRepo, jwtMgr)
	imageSvc := service.NewImageService(imageRepo, cfg.UploadDir, cfg.ImageMaxMB, baseURL)

	authH  := handler.NewAuthHandler(authSvc)
	imageH := handler.NewImageHandler(imageSvc)

	// ── 4. 초기 관리자 계정 시드 ────────────────────────────
	seedAdmin(authSvc, cfg)

	// ── 5. chi 라우터 설정 ───────────────────────────────────
	r := chi.NewRouter()

	// 글로벌 미들웨어
	r.Use(chimw.Recoverer)
	r.Use(chimw.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.CORS(cfg.CORSOrigins))

	// 정적 파일 (업로드 이미지)
	_ = os.MkdirAll(cfg.UploadDir, 0755)
	r.Handle("/uploads/*",
		http.StripPrefix("/uploads/",
			http.FileServer(http.Dir(cfg.UploadDir))))

	// 헬스체크
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		middleware.JSON(w, http.StatusOK, map[string]string{
			"status":  "ok",
			"service": "ogunwoo-api",
			"version": "1.0.0",
			"time":    time.Now().Format(time.RFC3339),
		})
	})

	// API v1
	r.Route("/api/v1", func(r chi.Router) {

		// ── Auth ─────────────────────────────────────────
		r.Route("/auth", func(r chi.Router) {
			r.Post("/login",    authH.Login)
			r.Post("/register", authH.Register)
			r.With(middleware.JWTAuth(jwtMgr)).Get("/me", authH.Me)
		})

		// ── Images ───────────────────────────────────────
		r.Route("/images", func(r chi.Router) {
			// 공개 (선택 인증 - 좋아요 여부 포함)
			r.With(middleware.JWTOptional(jwtMgr)).Get("/", imageH.List)
			r.With(middleware.JWTOptional(jwtMgr)).Get("/latest", imageH.Latest)
			r.With(middleware.JWTOptional(jwtMgr)).Get("/{id}", imageH.GetOne)

			// 관리자 전용
			r.Group(func(r chi.Router) {
				r.Use(middleware.JWTAuth(jwtMgr))
				r.Use(middleware.AdminOnly)
				r.Post("/", imageH.Upload)
				r.Put("/{id}", imageH.Update)
				r.Delete("/{id}", imageH.Delete)
			})

			// 좋아요 (로그인 필요)
			r.With(middleware.JWTAuth(jwtMgr)).Post("/{id}/like", imageH.Like)
		})
	})

	// ── 6. 서버 시작 ────────────────────────────────────────
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.Port),
		Handler:      r,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 60 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	go func() {
		log.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
		log.Printf("🚀 오건우닷컴 API 서버 시작")
		log.Printf("   주소:    http://0.0.0.0:%s", cfg.Port)
		log.Printf("   환경:    %s", cfg.Env)
		log.Printf("   DB:     %s@%s/%s", cfg.DBUser, cfg.DBHost, cfg.DBName)
		log.Printf("   관리자:  %s", cfg.AdminEmail)
		log.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")

		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("[main] 서버 오류: %v", err)
		}
	}()

	// ── 7. Graceful Shutdown ─────────────────────────────────
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("[main] 서버 종료 신호 수신...")
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("[main] 강제 종료: %v", err)
	}
	log.Println("[main] ✅ 서버 정상 종료")
}

// seedAdmin 초기 관리자 계정 생성 (없으면 생성, 있으면 패스)
func seedAdmin(svc *service.AuthService, cfg *config.Config) {
	_, err := svc.Register(&domain.RegisterRequest{
		Email:    cfg.AdminEmail,
		Password: cfg.AdminPassword,
		Role:     domain.RoleAdmin,
	})
	if err != nil {
		// 이미 존재하는 경우 무시
		if err == service.ErrEmailDuplicate {
			log.Printf("[seed] 관리자 계정 이미 존재: %s", cfg.AdminEmail)
			return
		}
		log.Printf("[seed] 관리자 생성 실패: %v", err)
		return
	}
	log.Printf("[seed] ✅ 관리자 계정 생성: %s", cfg.AdminEmail)
}
