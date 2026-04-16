package repository

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/ogunwoo/server/internal/domain"
)

type ImageRepository struct {
	db *sql.DB
}

func NewImageRepository(db *sql.DB) *ImageRepository {
	return &ImageRepository{db: db}
}

// Create 이미지 저장
func (r *ImageRepository) Create(img *domain.Image) error {
	img.ID = uuid.New().String()
	now := time.Now()
	img.CreatedAt = now
	img.UpdatedAt = now

	tagsJSON, err := json.Marshal(img.Tags)
	if err != nil {
		tagsJSON = []byte("[]")
	}

	_, err = r.db.Exec(`
		INSERT INTO images
		  (id, image_url, thumbnail_url, description, tags, category,
		   like_count, comment_count, uploaded_by, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, 0, 0, ?, ?, ?)`,
		img.ID, img.ImageURL, img.ThumbnailURL, img.Description,
		string(tagsJSON), img.Category, img.UploadedBy,
		img.CreatedAt, img.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("image create: %w", err)
	}
	return nil
}

// FindByID 단건 조회
func (r *ImageRepository) FindByID(id, viewerID string) (*domain.Image, error) {
	row := r.db.QueryRow(`
		SELECT id, image_url, thumbnail_url, description, tags, category,
		       like_count, comment_count, uploaded_by, created_at, updated_at
		FROM images WHERE id = ?`, id)

	img, err := scanImage(row)
	if err != nil {
		return nil, err
	}

	if viewerID != "" {
		img.IsLiked = r.isLiked(img.ID, viewerID)
	}
	return img, nil
}

// FindAll 페이지네이션 목록
func (r *ImageRepository) FindAll(params domain.ImageListParams, viewerID string) (*domain.ImageListResponse, error) {
	if params.Page < 1 {
		params.Page = 1
	}
	if params.Limit < 1 || params.Limit > 50 {
		params.Limit = 20
	}

	// WHERE 조건 동적 빌드
	where := []string{"1=1"}
	args := []any{}

	if params.Category != "" {
		where = append(where, "category = ?")
		args = append(args, params.Category)
	}
	if params.Tag != "" {
		where = append(where, "JSON_CONTAINS(tags, JSON_QUOTE(?))")
		args = append(args, params.Tag)
	}

	whereClause := strings.Join(where, " AND ")

	// 총 개수
	var total int
	if err := r.db.QueryRow(
		"SELECT COUNT(*) FROM images WHERE "+whereClause, args...,
	).Scan(&total); err != nil {
		return nil, fmt.Errorf("count: %w", err)
	}

	totalPages := int(math.Ceil(float64(total) / float64(params.Limit)))
	offset := (params.Page - 1) * params.Limit

	// 정렬
	orderBy := "created_at DESC"
	if params.Sort == "popular" {
		orderBy = "like_count DESC, created_at DESC"
	}

	// 목록 조회
	queryArgs := append(args, params.Limit, offset)
	rows, err := r.db.Query(
		"SELECT id, image_url, thumbnail_url, description, tags, category, "+
			"like_count, comment_count, uploaded_by, created_at, updated_at "+
			"FROM images WHERE "+whereClause+
			" ORDER BY "+orderBy+" LIMIT ? OFFSET ?",
		queryArgs...,
	)
	if err != nil {
		return nil, fmt.Errorf("list query: %w", err)
	}
	defer rows.Close()

	images := make([]domain.Image, 0)
	for rows.Next() {
		img, err := scanImageRow(rows)
		if err != nil {
			return nil, err
		}
		images = append(images, *img)
	}

	// 좋아요 여부 일괄 처리
	if viewerID != "" && len(images) > 0 {
		r.fillLikes(images, viewerID)
	}

	return &domain.ImageListResponse{
		Images:     images,
		Total:      total,
		Page:       params.Page,
		Limit:      params.Limit,
		TotalPages: totalPages,
		HasNext:    params.Page < totalPages,
	}, nil
}

// Update 이미지 메타 수정
func (r *ImageRepository) Update(id string, req *domain.UpdateImageRequest) (*domain.Image, error) {
	sets := []string{"updated_at = NOW()"}
	args := []any{}

	if req.Description != nil {
		sets = append(sets, "description = ?")
		args = append(args, *req.Description)
	}
	if req.Category != nil {
		sets = append(sets, "category = ?")
		args = append(args, *req.Category)
	}
	if req.Tags != nil {
		b, _ := json.Marshal(req.Tags)
		sets = append(sets, "tags = ?")
		args = append(args, string(b))
	}

	args = append(args, id)
	_, err := r.db.Exec(
		"UPDATE images SET "+strings.Join(sets, ", ")+" WHERE id = ?",
		args...,
	)
	if err != nil {
		return nil, fmt.Errorf("image update: %w", err)
	}

	return r.FindByID(id, "")
}

// Delete 이미지 삭제
func (r *ImageRepository) Delete(id string) error {
	res, err := r.db.Exec("DELETE FROM images WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("image delete: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	// 좋아요도 함께 삭제
	r.db.Exec("DELETE FROM image_likes WHERE image_id = ?", id)
	return nil
}

// ToggleLike 좋아요 토글 (트랜잭션)
func (r *ImageRepository) ToggleLike(imageID, userID string) (bool, int, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return false, 0, err
	}
	defer tx.Rollback()

	var exists int
	tx.QueryRow(
		"SELECT COUNT(*) FROM image_likes WHERE image_id=? AND user_id=?",
		imageID, userID,
	).Scan(&exists)

	var liked bool
	if exists > 0 {
		// 좋아요 취소
		if _, err := tx.Exec("DELETE FROM image_likes WHERE image_id=? AND user_id=?", imageID, userID); err != nil {
			return false, 0, fmt.Errorf("like delete: %w", err)
		}
		if _, err := tx.Exec("UPDATE images SET like_count = GREATEST(like_count-1, 0) WHERE id=?", imageID); err != nil {
			return false, 0, fmt.Errorf("like count decrement: %w", err)
		}
		liked = false
	} else {
		// 좋아요 추가
		if _, err := tx.Exec("INSERT INTO image_likes (image_id, user_id, created_at) VALUES (?,?,NOW())", imageID, userID); err != nil {
			return false, 0, fmt.Errorf("like insert: %w", err)
		}
		if _, err := tx.Exec("UPDATE images SET like_count = like_count+1 WHERE id=?", imageID); err != nil {
			return false, 0, fmt.Errorf("like count increment: %w", err)
		}
		liked = true
	}

	if err := tx.Commit(); err != nil {
		return false, 0, err
	}

	var count int
	r.db.QueryRow("SELECT like_count FROM images WHERE id=?", imageID).Scan(&count)
	return liked, count, nil
}

// ─── 내부 헬퍼 ────────────────────────────────────────────────

func scanImage(row *sql.Row) (*domain.Image, error) {
	img := &domain.Image{}
	var tagsJSON string
	err := row.Scan(
		&img.ID, &img.ImageURL, &img.ThumbnailURL, &img.Description,
		&tagsJSON, &img.Category,
		&img.LikeCount, &img.CommentCount, &img.UploadedBy,
		&img.CreatedAt, &img.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	json.Unmarshal([]byte(tagsJSON), &img.Tags)
	if img.Tags == nil {
		img.Tags = []string{}
	}
	return img, nil
}

func scanImageRow(rows *sql.Rows) (*domain.Image, error) {
	img := &domain.Image{}
	var tagsJSON string
	err := rows.Scan(
		&img.ID, &img.ImageURL, &img.ThumbnailURL, &img.Description,
		&tagsJSON, &img.Category,
		&img.LikeCount, &img.CommentCount, &img.UploadedBy,
		&img.CreatedAt, &img.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	json.Unmarshal([]byte(tagsJSON), &img.Tags)
	if img.Tags == nil {
		img.Tags = []string{}
	}
	return img, nil
}

func (r *ImageRepository) isLiked(imageID, userID string) bool {
	var cnt int
	r.db.QueryRow(
		"SELECT COUNT(*) FROM image_likes WHERE image_id=? AND user_id=?",
		imageID, userID,
	).Scan(&cnt)
	return cnt > 0
}

func (r *ImageRepository) fillLikes(images []domain.Image, userID string) {
	ids := make([]string, len(images))
	for i, img := range images {
		ids[i] = "?"
		_ = img
	}
	args := make([]any, len(images)+1)
	for i, img := range images {
		args[i] = images[i].ID
		_ = img
	}
	args[len(images)] = userID

	rows, err := r.db.Query(
		"SELECT image_id FROM image_likes WHERE image_id IN ("+
			strings.Join(ids, ",")+") AND user_id=?",
		args...,
	)
	if err != nil {
		return
	}
	defer rows.Close()

	liked := map[string]bool{}
	for rows.Next() {
		var imgID string
		rows.Scan(&imgID)
		liked[imgID] = true
	}

	for i := range images {
		images[i].IsLiked = liked[images[i].ID]
	}
}

// isDuplicate MySQL 중복 에러 감지
func isDuplicate(err error) bool {
	return err != nil && strings.Contains(err.Error(), "Duplicate entry")
}
