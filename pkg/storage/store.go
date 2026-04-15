package storage

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"sync"
	"time"

	"ogunwoo/domain"
)

type Store struct {
	mu         sync.RWMutex
	images     map[string]*domain.Image
	users      map[string]*domain.User
	emailIndex map[string]string
	likes      map[string]map[string]bool
	nextSeq    int
}

func NewStore() *Store {
	s := &Store{
		images:     make(map[string]*domain.Image),
		users:      make(map[string]*domain.User),
		emailIndex: make(map[string]string),
		likes:      make(map[string]map[string]bool),
		nextSeq:    1,
	}
	s.seedImages()
	return s
}

func (s *Store) SeedAdmin(email, passwordHash string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.emailIndex[email]; exists {
		return
	}
	user := &domain.User{
		ID:           s.newID("usr"),
		Email:        email,
		PasswordHash: passwordHash,
		Role:         domain.RoleAdmin,
		CreatedAt:    time.Now(),
	}
	s.users[user.ID] = user
	s.emailIndex[email] = user.ID
}

func (s *Store) CreateImage(img *domain.Image) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	img.ID = s.newID("img")
	now := time.Now()
	img.CreatedAt = now
	img.UpdatedAt = now
	cp := *img
	s.images[img.ID] = &cp
	return nil
}

func (s *Store) GetImage(id, viewerID string) (*domain.Image, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	img, ok := s.images[id]
	if !ok {
		return nil, fmt.Errorf("image not found")
	}
	cp := *img
	if viewerID != "" {
		cp.IsLiked = s.isLiked(id, viewerID)
	}
	return &cp, nil
}

func (s *Store) ListImages(params domain.ImageListParams, viewerID string) *domain.ImageListResponse {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var filtered []*domain.Image
	for _, img := range s.images {
		if params.Category != "" && img.Category != params.Category {
			continue
		}
		if params.Tag != "" {
			found := false
			for _, t := range img.Tags {
				if strings.Contains(t, params.Tag) {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}
		filtered = append(filtered, img)
	}

	sort.Slice(filtered, func(i, j int) bool {
		return filtered[i].CreatedAt.After(filtered[j].CreatedAt)
	})

	total := len(filtered)
	if params.Limit <= 0 {
		params.Limit = 20
	}
	if params.Page <= 0 {
		params.Page = 1
	}
	totalPages := int(math.Ceil(float64(total) / float64(params.Limit)))

	start := (params.Page - 1) * params.Limit
	end := start + params.Limit
	if start >= total { start = total }
	if end > total   { end = total }

	page := filtered[start:end]
	result := make([]domain.Image, len(page))
	for i, img := range page {
		cp := *img
		if viewerID != "" {
			cp.IsLiked = s.isLiked(img.ID, viewerID)
		}
		result[i] = cp
	}

	return &domain.ImageListResponse{
		Images: result, Total: total,
		Page: params.Page, Limit: params.Limit,
		TotalPages: totalPages, HasNext: params.Page < totalPages,
	}
}

func (s *Store) UpdateImage(id string, req *domain.UpdateImageRequest) (*domain.Image, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	img, ok := s.images[id]
	if !ok {
		return nil, fmt.Errorf("image not found")
	}
	if req.Description != nil { img.Description = *req.Description }
	if req.Category != nil    { img.Category = *req.Category }
	if req.Tags != nil        { img.Tags = req.Tags }
	img.UpdatedAt = time.Now()
	cp := *img
	return &cp, nil
}

func (s *Store) DeleteImage(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.images[id]; !ok {
		return fmt.Errorf("image not found")
	}
	delete(s.images, id)
	delete(s.likes, id)
	return nil
}

func (s *Store) ToggleLike(imageID, userID string) (bool, int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	img, ok := s.images[imageID]
	if !ok {
		return false, 0, fmt.Errorf("image not found")
	}
	if s.likes[imageID] == nil {
		s.likes[imageID] = make(map[string]bool)
	}
	var liked bool
	if s.likes[imageID][userID] {
		delete(s.likes[imageID], userID)
		if img.LikeCount > 0 { img.LikeCount-- }
		liked = false
	} else {
		s.likes[imageID][userID] = true
		img.LikeCount++
		liked = true
	}
	return liked, img.LikeCount, nil
}

func (s *Store) CreateUser(user *domain.User) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.emailIndex[user.Email]; exists {
		return fmt.Errorf("email already exists")
	}
	user.ID = s.newID("usr")
	user.CreatedAt = time.Now()
	cp := *user
	s.users[user.ID] = &cp
	s.emailIndex[user.Email] = user.ID
	return nil
}

func (s *Store) GetUserByEmail(email string) (*domain.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	id, ok := s.emailIndex[email]
	if !ok {
		return nil, fmt.Errorf("user not found")
	}
	cp := *s.users[id]
	return &cp, nil
}

func (s *Store) GetUserByID(id string) (*domain.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	user, ok := s.users[id]
	if !ok {
		return nil, fmt.Errorf("user not found")
	}
	cp := *user
	return &cp, nil
}

func (s *Store) newID(prefix string) string {
	id := fmt.Sprintf("%s_%06d", prefix, s.nextSeq)
	s.nextSeq++
	return id
}

func (s *Store) isLiked(imageID, userID string) bool {
	if m, ok := s.likes[imageID]; ok {
		return m[userID]
	}
	return false
}

func (s *Store) seedImages() {
	categories := []string{"공식 화보", "이벤트", "팬미팅", "비하인드"}
	tags := [][]string{
		{"#오건우", "#해병대", "#화보", "#공식"},
		{"#오건우", "#이벤트", "#팬미팅", "#2025"},
		{"#오건우", "#비하인드", "#현장컷"},
		{"#오건우", "#해병대", "#단독"},
	}
	descs := []string{
		"공식 화보 촬영 현장. 강인한 해병 정신을 담은 2025 시즌 대표 컷.",
		"팬미팅 현장 스케치. 팬들과 함께한 특별한 순간.",
		"봄 시즌 단독 촬영. 계절을 관통하는 시선.",
		"비하인드 컷. 촬영 현장의 날것 그대로.",
	}
	for i := 0; i < 20; i++ {
		ci := i % len(categories)
		img := &domain.Image{
			ID:           s.newID("img"),
			ImageURL:     fmt.Sprintf("https://picsum.photos/seed/%d/800/800", i+1),
			ThumbnailURL: fmt.Sprintf("https://picsum.photos/seed/%d/400/400", i+1),
			Description:  descs[ci],
			Tags:         tags[ci],
			Category:     categories[ci],
			LikeCount:    (i+1)*137 % 2000,
			CommentCount: (i+1)*17 % 200,
			UploadedBy:   "system",
			CreatedAt:    time.Now().Add(-time.Duration(i*3) * 24 * time.Hour),
			UpdatedAt:    time.Now().Add(-time.Duration(i*3) * 24 * time.Hour),
		}
		s.images[img.ID] = img
	}
}