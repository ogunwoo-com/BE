package service

import (
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/ogunwoo/server/internal/domain"
	"github.com/ogunwoo/server/internal/repository"
)

var (
	ErrNotFound     = errors.New("이미지를 찾을 수 없습니다")
	ErrFileTooLarge = errors.New("파일 크기 초과")
	ErrInvalidType  = errors.New("지원하지 않는 파일 형식 (JPG, PNG, WEBP만 가능)")
)

var allowedExts = map[string]bool{
	".jpg": true, ".jpeg": true, ".png": true, ".webp": true,
}

type ImageService struct {
	imageRepo  *repository.ImageRepository
	uploadDir  string
	maxSizeMB  int64
	baseURL    string
}

func NewImageService(
	imageRepo *repository.ImageRepository,
	uploadDir string,
	maxSizeMB int64,
	baseURL string,
) *ImageService {
	_ = os.MkdirAll(uploadDir, 0755)
	return &ImageService{
		imageRepo: imageRepo,
		uploadDir: uploadDir,
		maxSizeMB: maxSizeMB,
		baseURL:   strings.TrimRight(baseURL, "/"),
	}
}

// Upload 파일 저장 후 DB Insert
func (s *ImageService) Upload(
	file multipart.File,
	header *multipart.FileHeader,
	req *domain.CreateImageRequest,
	uploaderID string,
) (*domain.Image, error) {
	// 파일 크기 검증
	if header.Size > s.maxSizeMB*1024*1024 {
		return nil, ErrFileTooLarge
	}

	// 확장자 검증
	ext := strings.ToLower(filepath.Ext(header.Filename))
	if !allowedExts[ext] {
		return nil, ErrInvalidType
	}

	// 파일명: timestamp_random.ext
	filename := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
	savePath := filepath.Join(s.uploadDir, filename)

	out, err := os.Create(savePath)
	if err != nil {
		return nil, fmt.Errorf("파일 생성 실패: %w", err)
	}
	defer out.Close()

	if _, err := io.Copy(out, file); err != nil {
		os.Remove(savePath)
		return nil, fmt.Errorf("파일 저장 실패: %w", err)
	}

	imageURL := fmt.Sprintf("%s/uploads/%s", s.baseURL, filename)

	img := &domain.Image{
		ImageURL:     imageURL,
		ThumbnailURL: imageURL, // TODO: 썸네일 생성 로직 추가
		Description:  req.Description,
		Tags:         req.Tags,
		Category:     req.Category,
		UploadedBy:   uploaderID,
	}

	if img.Tags == nil {
		img.Tags = []string{}
	}

	if err := s.imageRepo.Create(img); err != nil {
		os.Remove(savePath)
		return nil, fmt.Errorf("DB 저장 실패: %w", err)
	}

	return img, nil
}

// GetByID 단건 조회
func (s *ImageService) GetByID(id, viewerID string) (*domain.Image, error) {
	img, err := s.imageRepo.FindByID(id, viewerID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return img, nil
}

// GetList 목록 조회
func (s *ImageService) GetList(params domain.ImageListParams, viewerID string) (*domain.ImageListResponse, error) {
	return s.imageRepo.FindAll(params, viewerID)
}

// Update 메타 수정
func (s *ImageService) Update(id string, req *domain.UpdateImageRequest) (*domain.Image, error) {
	// 존재 확인
	if _, err := s.imageRepo.FindByID(id, ""); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	img, err := s.imageRepo.Update(id, req)
	if err != nil {
		return nil, fmt.Errorf("update: %w", err)
	}
	return img, nil
}

// Delete 이미지 삭제
func (s *ImageService) Delete(id string) error {
	if err := s.imageRepo.Delete(id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrNotFound
		}
		return err
	}
	return nil
}

// ToggleLike 좋아요 토글
func (s *ImageService) ToggleLike(imageID, userID string) (*domain.LikeResponse, error) {
	liked, count, err := s.imageRepo.ToggleLike(imageID, userID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &domain.LikeResponse{Liked: liked, LikeCount: count}, nil
}
