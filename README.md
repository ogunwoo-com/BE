# 오건우닷컴 API 서버

해병대 컨셉 이미지 아카이빙 서비스 백엔드

## 기술 스택

- **언어**: Go 1.22
- **라우터**: go-chi/chi v5
- **DB**: MySQL 8.0 (`database/sql` + `go-sql-driver/mysql`)
- **인증**: JWT (HS256, `golang-jwt/jwt`)
- **인프라**: Docker + Docker Compose

---

## 빠른 시작

### 1. 환경변수 설정
```bash
cp .env.example .env
# .env 편집 (DB 비밀번호, JWT_SECRET 등)
```

### 2. Docker로 실행 (권장)
```bash
make docker-up
# MySQL + 서버 동시 시작
```

### 3. 로컬 실행 (MySQL 별도 필요)
```bash
make build
make run
```

---

## API 엔드포인트

### 헬스체크
```
GET /health
```

### 인증
| Method | Path | 설명 | 인증 |
|--------|------|------|------|
| POST | `/api/v1/auth/login` | 로그인 | 불필요 |
| POST | `/api/v1/auth/register` | 회원가입 | 불필요 |
| GET  | `/api/v1/auth/me` | 내 정보 | JWT 필수 |

### 이미지
| Method | Path | 설명 | 인증 |
|--------|------|------|------|
| GET    | `/api/v1/images` | 목록 조회 | 선택 |
| GET    | `/api/v1/images/latest` | 최신 이미지 | 선택 |
| GET    | `/api/v1/images/{id}` | 단건 조회 | 선택 |
| POST   | `/api/v1/images` | 업로드 | **관리자** |
| PUT    | `/api/v1/images/{id}` | 수정 | **관리자** |
| DELETE | `/api/v1/images/{id}` | 삭제 | **관리자** |
| POST   | `/api/v1/images/{id}/like` | 좋아요 토글 | JWT 필수 |

---

## 요청/응답 예시

### 로그인
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@ogunwoo.com","password":"admin1234"}'
```
```json
{
  "success": true,
  "data": {
    "access_token": "eyJhbGci...",
    "token_type": "Bearer",
    "expires_in": 86400,
    "user": { "id": "...", "email": "admin@ogunwoo.com", "role": "admin" }
  }
}
```

### 이미지 목록 (페이지네이션 + 필터)
```bash
curl "http://localhost:8080/api/v1/images?page=1&limit=20&category=공식 화보&sort=latest"
```

### 이미지 업로드 (관리자)
```bash
curl -X POST http://localhost:8080/api/v1/images \
  -H "Authorization: Bearer {TOKEN}" \
  -F "file=@photo.jpg" \
  -F "description=2025 공식 화보" \
  -F "category=공식 화보" \
  -F "tags[]=#오건우" \
  -F "tags[]=#해병대"
```

### 좋아요 토글
```bash
curl -X POST http://localhost:8080/api/v1/images/{id}/like \
  -H "Authorization: Bearer {TOKEN}"
```
```json
{ "success": true, "data": { "liked": true, "like_count": 100 } }
```

---

## DB 스키마

### users
| 컬럼 | 타입 | 설명 |
|------|------|------|
| id | VARCHAR(36) | UUID PK |
| email | VARCHAR(255) | UNIQUE |
| password_hash | VARCHAR(255) | SHA-256+salt |
| role | VARCHAR(20) | admin / viewer |
| created_at | DATETIME | |
| updated_at | DATETIME | ON UPDATE |

### images
| 컬럼 | 타입 | 설명 |
|------|------|------|
| id | VARCHAR(36) | UUID PK |
| image_url | VARCHAR(1024) | 원본 URL |
| thumbnail_url | VARCHAR(1024) | 썸네일 URL |
| description | TEXT | 설명 |
| tags | JSON | 태그 배열 |
| category | VARCHAR(100) | 카테고리 |
| like_count | INT | 좋아요 수 |
| comment_count | INT | 댓글 수 |
| uploaded_by | VARCHAR(36) | user.id |
| created_at | DATETIME | |
| updated_at | DATETIME | |

### image_likes
| 컬럼 | 타입 | 설명 |
|------|------|------|
| image_id | VARCHAR(36) | PK(복합) |
| user_id | VARCHAR(36) | PK(복합) |
| created_at | DATETIME | |

---

## 프로젝트 구조

```
ogunwoo_server/
├── cmd/server/main.go         # 진입점 · DI · 라우터
├── internal/
│   ├── config/config.go       # 환경변수
│   ├── domain/models.go       # 도메인 모델 · DTO
│   ├── repository/            # MySQL CRUD
│   │   ├── user_repo.go
│   │   └── image_repo.go
│   ├── service/               # 비즈니스 로직
│   │   ├── auth_service.go
│   │   └── image_service.go
│   ├── handler/               # HTTP 핸들러
│   │   ├── auth_handler.go
│   │   └── image_handler.go
│   └── middleware/            # CORS · Logger · JWT · AdminOnly
│       └── middleware.go
├── pkg/
│   ├── auth/jwt.go            # JWT · 비밀번호 해싱
│   └── database/mysql.go      # 연결 · 마이그레이션
├── scripts/init.sql
├── docker-compose.yml
├── Dockerfile
├── Makefile
└── .env.example
```

## 환경변수

| 키 | 기본값 | 설명 |
|----|--------|------|
| SERVER_PORT | 8080 | 서버 포트 |
| DB_HOST | localhost | MySQL 호스트 |
| DB_PORT | 3306 | MySQL 포트 |
| DB_USER | ogunwoo | DB 사용자 |
| DB_PASSWORD | - | DB 비밀번호 |
| DB_NAME | ogunwoo_db | DB 이름 |
| JWT_SECRET | - | JWT 서명 키 (필수) |
| JWT_EXPIRE_HOURS | 24 | 토큰 만료 시간 |
| IMAGE_MAX_MB | 20 | 최대 업로드 크기 |
| UPLOAD_DIR | ./uploads | 파일 저장 경로 |
| ADMIN_EMAIL | admin@ogunwoo.com | 초기 관리자 |
| ADMIN_PASSWORD | admin1234 | 초기 관리자 비밀번호 |
