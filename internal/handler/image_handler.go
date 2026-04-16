package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/ogunwoo/server/internal/domain"
	"github.com/ogunwoo/server/internal/middleware"
	"github.com/ogunwoo/server/internal/service"
)

type ImageHandler struct {
	svc *service.ImageService
}

func NewImageHandler(svc *service.ImageService) *ImageHandler {
	return &ImageHandler{svc: svc}
}

// GET /api/v1/images
// Query: page, limit, category, tag, sort
func (h *ImageHandler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	params := domain.ImageListParams{
		Page:     queryInt(q.Get("page"), 1),
		Limit:    queryInt(q.Get("limit"), 20),
		Category: q.Get("category"),
		Tag:      q.Get("tag"),
		Sort:     q.Get("sort"),
	}

	viewerID := middleware.GetUserID(r)
	result, err := h.svc.GetList(params, viewerID)
	if err != nil {
		middleware.InternalError(w, "목록 조회 실패")
		return
	}
	middleware.OK(w, result)
}

// GET /api/v1/images/latest?limit=20
func (h *ImageHandler) Latest(w http.ResponseWriter, r *http.Request) {
	limit := queryInt(r.URL.Query().Get("limit"), 20)
	params := domain.ImageListParams{Page: 1, Limit: limit, Sort: "latest"}
	viewerID := middleware.GetUserID(r)

	result, err := h.svc.GetList(params, viewerID)
	if err != nil {
		middleware.InternalError(w, "최신 이미지 조회 실패")
		return
	}
	middleware.OK(w, result.Images)
}

// GET /api/v1/images/{id}
func (h *ImageHandler) GetOne(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	viewerID := middleware.GetUserID(r)

	img, err := h.svc.GetByID(id, viewerID)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			middleware.NotFound(w, err.Error())
			return
		}
		middleware.InternalError(w, "이미지 조회 실패")
		return
	}
	middleware.OK(w, img)
}

// POST /api/v1/images  (multipart/form-data)
// Form: file, description, tags[], category
func (h *ImageHandler) Upload(w http.ResponseWriter, r *http.Request) {
	maxBytes := int64(20) * 1024 * 1024
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes)

	if err := r.ParseMultipartForm(maxBytes); err != nil {
		middleware.BadRequest(w, "파일 크기 초과 또는 폼 파싱 실패")
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		middleware.BadRequest(w, "file 필드가 필요합니다")
		return
	}
	defer file.Close()

	// Flutter (Dio) sends tags as "tags[]" keys; fall back to "tags" for other clients
	tags := r.Form["tags[]"]
	if len(tags) == 0 {
		tags = r.Form["tags"]
	}

	req := &domain.CreateImageRequest{
		Description: r.FormValue("description"),
		Tags:        tags,
		Category:    r.FormValue("category"),
	}

	uploaderID := middleware.GetUserID(r)
	img, err := h.svc.Upload(file, header, req, uploaderID)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrFileTooLarge):
			http.Error(w, err.Error(), http.StatusRequestEntityTooLarge)
		case errors.Is(err, service.ErrInvalidType):
			middleware.BadRequest(w, err.Error())
		default:
			middleware.InternalError(w, "업로드 실패")
		}
		return
	}

	middleware.Created(w, img)
}

// PUT /api/v1/images/{id}
func (h *ImageHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var req domain.UpdateImageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.BadRequest(w, "요청 형식이 올바르지 않습니다")
		return
	}

	img, err := h.svc.Update(id, &req)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			middleware.NotFound(w, err.Error())
			return
		}
		middleware.InternalError(w, "수정 실패")
		return
	}
	middleware.OK(w, img)
}

// DELETE /api/v1/images/{id}
func (h *ImageHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	if err := h.svc.Delete(id); err != nil {
		if errors.Is(err, service.ErrNotFound) {
			middleware.NotFound(w, err.Error())
			return
		}
		middleware.InternalError(w, "삭제 실패")
		return
	}
	middleware.OK(w, map[string]bool{"deleted": true})
}

// POST /api/v1/images/{id}/like
func (h *ImageHandler) Like(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	userID := middleware.GetUserID(r)

	resp, err := h.svc.ToggleLike(id, userID)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			middleware.NotFound(w, err.Error())
			return
		}
		middleware.InternalError(w, "좋아요 처리 실패")
		return
	}
	middleware.OK(w, resp)
}

// ─── 헬퍼 ─────────────────────────────────────────────────────
func queryInt(s string, fallback int) int {
	if v, err := strconv.Atoi(s); err == nil && v > 0 {
		return v
	}
	return fallback
}
