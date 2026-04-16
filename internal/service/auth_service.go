package service

import (
	"errors"
	"fmt"
	"strings"

	"github.com/ogunwoo/server/internal/domain"
	"github.com/ogunwoo/server/internal/repository"
	"github.com/ogunwoo/server/pkg/auth"
)

var (
	ErrInvalidCredentials = errors.New("이메일 또는 비밀번호가 올바르지 않습니다")
	ErrEmailDuplicate     = errors.New("이미 사용 중인 이메일입니다")
)

type AuthService struct {
	userRepo *repository.UserRepository
	jwtMgr   *auth.JWTManager
}

func NewAuthService(userRepo *repository.UserRepository, jwtMgr *auth.JWTManager) *AuthService {
	return &AuthService{userRepo: userRepo, jwtMgr: jwtMgr}
}

// Login 이메일/비밀번호 검증 후 JWT 발급
func (s *AuthService) Login(req *domain.LoginRequest) (*domain.LoginResponse, error) {
	email := strings.TrimSpace(strings.ToLower(req.Email))
	if email == "" || req.Password == "" {
		return nil, errors.New("이메일과 비밀번호를 입력하세요")
	}

	user, err := s.userRepo.FindByEmail(email)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, fmt.Errorf("login: %w", err)
	}

	if !auth.CheckPassword(req.Password, user.PasswordHash) {
		return nil, ErrInvalidCredentials
	}

	token, err := s.jwtMgr.Generate(user)
	if err != nil {
		return nil, fmt.Errorf("token generate: %w", err)
	}

	return &domain.LoginResponse{
		AccessToken: token,
		TokenType:   "Bearer",
		ExpiresIn:   s.jwtMgr.ExpireSeconds(),
		User:        *user,
	}, nil
}

// Register 새 유저 생성
func (s *AuthService) Register(req *domain.RegisterRequest) (*domain.LoginResponse, error) {
	email := strings.TrimSpace(strings.ToLower(req.Email))
	if email == "" {
		return nil, errors.New("이메일을 입력하세요")
	}
	if len(req.Password) < 6 {
		return nil, errors.New("비밀번호는 6자 이상이어야 합니다")
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		return nil, fmt.Errorf("hash: %w", err)
	}

	role := domain.RoleViewer // 회원가입 시 항상 viewer로 고정 (보안: 클라이언트 role 조작 방지)

	user := &domain.User{
		Email:        email,
		PasswordHash: hash,
		Role:         role,
	}

	if err := s.userRepo.Create(user); err != nil {
		if errors.Is(err, repository.ErrDuplicate) {
			return nil, ErrEmailDuplicate
		}
		return nil, fmt.Errorf("register: %w", err)
	}

	token, err := s.jwtMgr.Generate(user)
	if err != nil {
		return nil, err
	}

	return &domain.LoginResponse{
		AccessToken: token,
		TokenType:   "Bearer",
		ExpiresIn:   s.jwtMgr.ExpireSeconds(),
		User:        *user,
	}, nil
}

// CreateAdmin 관리자 계정 내부 생성 (시드 전용, role 강제 지정)
func (s *AuthService) CreateAdmin(email, password string) error {
	email = strings.TrimSpace(strings.ToLower(email))
	hash, err := auth.HashPassword(password)
	if err != nil {
		return fmt.Errorf("hash: %w", err)
	}
	user := &domain.User{
		Email:        email,
		PasswordHash: hash,
		Role:         domain.RoleAdmin,
	}
	if err := s.userRepo.Create(user); err != nil {
		if errors.Is(err, repository.ErrDuplicate) {
			return ErrEmailDuplicate
		}
		return fmt.Errorf("user create: %w", err)
	}
	return nil
}

// GetMe 현재 유저 정보
func (s *AuthService) GetMe(userID string) (*domain.User, error) {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, errors.New("사용자를 찾을 수 없습니다")
		}
		return nil, err
	}
	return user, nil
}
