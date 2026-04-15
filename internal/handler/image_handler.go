package handler

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"ogunwoo/domain"
	"ogunwoo/internal/middleware"
	"ogunwoo/pkg/storage"
)

type ImageHandler struct {
	store      *storage.Store
	maxSizeMB  int64
	uploadDir  string
}

func NewImageHandler(store *storage.Store, maxSizeMB int64) *ImageHandler {
	dir := "./uploads"
	_ = os.MkdirAll(dir, 0755)
	return &ImageHandler{store: store, maxSizeMB: maxSizeMB, uploadDir: dir}
}

// ─── GET /api/v1/images ──────────────────────────────────────
func (h *ImageHandler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	page, _ := strconv.Atoi(q.Get("page"))
	if page < 1 {
		page = 1
	}
	limit, _ := strconv.Atoi(q.Get("limit"))
	if limit < 1 || limit > 50 {
		limit = 20
	}

	params := domain.ImageListParams{
		Page:     page,
		Limit:    limit,
		Category: q.Get("category"),
		Tag:      q.Get("tag"),
	}

	viewerID := middleware.GetUserID(r)
	result := h.store.ListImages(params, viewerID)
	middleware.OK(w, result)
}

// ─── GET /api/v1/images/latest ───────────────────────────────
func (h *ImageHandler) Latest(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit < 1 || limit > 50 {
		limit = 20
	}

	params := domain.ImageListParams{Page: 1, Limit: limit}
	viewerID := middleware.GetUserID(r)
	result := h.store.ListImages(params, viewerID)
	middleware.OK(w, result.Images)
}

// ─── GET /api/v1/images/{id} ─────────────────────────────────
func (h *ImageHandler) GetOne(w http.ResponseWriter, r *http.Request, id string) {
	viewerID := middleware.GetUserID(r)
	img, err := h.store.GetImage(id, viewerID)
	if err != nil {
		middleware.NotFound(w, "이미지를 찾을 수 없습니다")
		return
	}
	middleware.OK(w, img)
}

// ─── POST /api/v1/images  (multipart) ────────────────────────
func (h *ImageHandler) Upload(w http.ResponseWriter, r *http.Request) {
	maxBytes := h.maxSizeMB * 1024 * 1024
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes)

	if err := r.ParseMultipartForm(maxBytes); err != nil {
		middleware.BadRequest(w, fmt.Sprintf("파일 크기는 %dMB 이하여야 합니다", h.maxSizeMB))
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		middleware.BadRequest(w, "file 필드가 필요합니다")
		return
	}
	defer file.Close()

	// 확장자 검증
	ext := strings.ToLower(filepath.Ext(header.Filename))
	allowed := map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".webp": true}
	if !allowed[ext] {
		middleware.BadRequest(w, "JPG, PNG, WEBP 파일만 업로드 가능합니다")
		return
	}

	// 파일 저장
	filename := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
	savePath := filepath.Join(h.uploadDir, filename)
	out, err := os.Create(savePath)
	if err != nil {
		middleware.InternalError(w, "파일 저장 실패")
		return
	}
	defer out.Close()
	if _, err := io.Copy(out, file); err != nil {
		middleware.InternalError(w, "파일 저장 실패")
		return
	}

	// 실제 환경에서는 S3 URL, 여기서는 로컬 경로
	imageURL := fmt.Sprintf("/uploads/%s", filename)

	// 태그 파싱
	tags := r.Form["tags"]
	if len(tags) == 0 && r.FormValue("tags") != "" {
		tags = strings.Split(r.FormValue("tags"), ",")
	}

	uploaderID := middleware.GetUserID(r)
	img := &domain.Image{
		ImageURL:     imageURL,
		ThumbnailURL: imageURL,
		Description:  r.FormValue("description"),
		Tags:         tags,
		Category:     r.FormValue("category"),
		UploadedBy:   uploaderID,
	}

	if err := h.store.CreateImage(img); err != nil {
		middleware.InternalError(w, "DB 저장 실패")
		return
	}

	middleware.Created(w, img)
}

// ─── PUT /api/v1/images/{id} ─────────────────────────────────
func (h *ImageHandler) Update(w http.ResponseWriter, r *http.Request, id string) {
	var req domain.UpdateImageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.BadRequest(w, "요청 형식이 올바르지 않습니다")
		return
	}

	img, err := h.store.UpdateImage(id, &req)
	if err != nil {
		middleware.NotFound(w, "이미지를 찾을 수 없습니다")
		return
	}
	middleware.OK(w, img)
}

// ─── DELETE /api/v1/images/{id} ──────────────────────────────
func (h *ImageHandler) Delete(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.store.DeleteImage(id); err != nil {
		middleware.NotFound(w, "이미지를 찾을 수 없습니다")
		return
	}
	middleware.OK(w, map[string]bool{"deleted": true})
}

// ─── POST /api/v1/images/{id}/like ───────────────────────────
func (h *ImageHandler) Like(w http.ResponseWriter, r *http.Request, id string) {
	userID := middleware.GetUserID(r)
	if userID == "" {
		middleware.JSON(w, http.StatusUnauthorized, domain.ErrorResponse{
			Code: "UNAUTHORIZED", Message: "로그인이 필요합니다",
		})
		return
	}

	liked, count, err := h.store.ToggleLike(id, userID)
	if err != nil {
		middleware.NotFound(w, "이미지를 찾을 수 없습니다")
		return
	}
	middleware.OK(w, map[string]any{"liked": liked, "like_count": count})
}