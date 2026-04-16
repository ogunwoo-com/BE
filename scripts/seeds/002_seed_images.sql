-- ============================================================
--  시드: 샘플 이미지 데이터 20건
--  ※ 관리자 계정(001_seed_admin.sql)이 먼저 생성되어 있어야 합니다.
-- ============================================================
USE ogunwoo_db;

-- 관리자 ID 가져오기
SET @admin_id = (SELECT id FROM users WHERE email = 'admin@ogunwoo.com' LIMIT 1);

-- 시드 이미지 삽입 (없으면 삽입, 있으면 무시)
INSERT IGNORE INTO images
    (id, image_url, thumbnail_url, description, tags, category,
     like_count, comment_count, uploaded_by, created_at, updated_at)
VALUES

-- 공식 화보
(UUID(), 'https://picsum.photos/seed/1/800/800',  'https://picsum.photos/seed/1/400/400',
 '공식 화보 촬영 현장. 강인한 해병 정신을 담은 2025 시즌 대표 컷.',
 '["#오건우","#해병대","#화보","#공식"]', '공식 화보', 1370, 170, @admin_id,
 DATE_SUB(NOW(), INTERVAL 1 DAY),  DATE_SUB(NOW(), INTERVAL 1 DAY)),

(UUID(), 'https://picsum.photos/seed/2/800/800',  'https://picsum.photos/seed/2/400/400',
 '봄 시즌 공식 화보 2탄. 깔끔한 화이트 배경의 단독 컷.',
 '["#오건우","#봄화보","#공식","#2025"]', '공식 화보', 980, 120, @admin_id,
 DATE_SUB(NOW(), INTERVAL 4 DAY),  DATE_SUB(NOW(), INTERVAL 4 DAY)),

(UUID(), 'https://picsum.photos/seed/3/800/800',  'https://picsum.photos/seed/3/400/400',
 '2025 시즌 컨셉 화보. 해병대의 강인함과 부드러움의 조화.',
 '["#오건우","#컨셉화보","#시즌","#공식"]', '공식 화보', 1540, 210, @admin_id,
 DATE_SUB(NOW(), INTERVAL 7 DAY),  DATE_SUB(NOW(), INTERVAL 7 DAY)),

(UUID(), 'https://picsum.photos/seed/4/800/800',  'https://picsum.photos/seed/4/400/400',
 '잡지 화보 커버 촬영. 붉은 기개를 담은 역대 최고의 컷.',
 '["#오건우","#잡지","#커버","#화보"]', '공식 화보', 2100, 380, @admin_id,
 DATE_SUB(NOW(), INTERVAL 10 DAY), DATE_SUB(NOW(), INTERVAL 10 DAY)),

(UUID(), 'https://picsum.photos/seed/5/800/800',  'https://picsum.photos/seed/5/400/400',
 '겨울 시즌 단독 화보. 차가운 배경 속 뜨거운 눈빛.',
 '["#오건우","#겨울화보","#단독","#공식"]', '공식 화보', 870, 95, @admin_id,
 DATE_SUB(NOW(), INTERVAL 14 DAY), DATE_SUB(NOW(), INTERVAL 14 DAY)),

-- 이벤트
(UUID(), 'https://picsum.photos/seed/6/800/800',  'https://picsum.photos/seed/6/400/400',
 '2025 서울 팬콘서트 현장. 2000명의 팬과 함께한 특별한 밤.',
 '["#오건우","#팬콘서트","#이벤트","#2025"]', '이벤트', 1820, 290, @admin_id,
 DATE_SUB(NOW(), INTERVAL 3 DAY),  DATE_SUB(NOW(), INTERVAL 3 DAY)),

(UUID(), 'https://picsum.photos/seed/7/800/800',  'https://picsum.photos/seed/7/400/400',
 '브랜드 론칭 행사 참석. 레드카펫을 빛낸 존재감.',
 '["#오건우","#론칭행사","#레드카펫","#이벤트"]', '이벤트', 760, 88, @admin_id,
 DATE_SUB(NOW(), INTERVAL 8 DAY),  DATE_SUB(NOW(), INTERVAL 8 DAY)),

(UUID(), 'https://picsum.photos/seed/8/800/800',  'https://picsum.photos/seed/8/400/400',
 '자선 행사 참여. 나눔의 마음을 실천하는 따뜻한 하루.',
 '["#오건우","#자선행사","#나눔","#이벤트"]', '이벤트', 1240, 165, @admin_id,
 DATE_SUB(NOW(), INTERVAL 12 DAY), DATE_SUB(NOW(), INTERVAL 12 DAY)),

(UUID(), 'https://picsum.photos/seed/9/800/800',  'https://picsum.photos/seed/9/400/400',
 '패션위크 참석 현장. 스트릿 스냅으로 포착된 완벽한 룩.',
 '["#오건우","#패션위크","#스트릿","#이벤트"]', '이벤트', 1680, 220, @admin_id,
 DATE_SUB(NOW(), INTERVAL 18 DAY), DATE_SUB(NOW(), INTERVAL 18 DAY)),

-- 팬미팅
(UUID(), 'https://picsum.photos/seed/10/800/800', 'https://picsum.photos/seed/10/400/400',
 '2025 상반기 팬미팅 현장. 팬들과 눈 맞추며 나눈 소중한 시간.',
 '["#오건우","#팬미팅","#2025상반기","#팬사랑"]', '팬미팅', 3200, 540, @admin_id,
 DATE_SUB(NOW(), INTERVAL 2 DAY),  DATE_SUB(NOW(), INTERVAL 2 DAY)),

(UUID(), 'https://picsum.photos/seed/11/800/800', 'https://picsum.photos/seed/11/400/400',
 '팬미팅 포토타임. 팬 한 명 한 명과 함께한 특별한 순간.',
 '["#오건우","#팬미팅","#포토타임","#팬사랑"]', '팬미팅', 2760, 412, @admin_id,
 DATE_SUB(NOW(), INTERVAL 5 DAY),  DATE_SUB(NOW(), INTERVAL 5 DAY)),

(UUID(), 'https://picsum.photos/seed/12/800/800', 'https://picsum.photos/seed/12/400/400',
 '팬미팅 무대 공연 스케치. 라이브 무대를 빛낸 퍼포먼스.',
 '["#오건우","#팬미팅","#무대","#퍼포먼스"]', '팬미팅', 1950, 310, @admin_id,
 DATE_SUB(NOW(), INTERVAL 9 DAY),  DATE_SUB(NOW(), INTERVAL 9 DAY)),

(UUID(), 'https://picsum.photos/seed/13/800/800', 'https://picsum.photos/seed/13/400/400',
 '해외 팬미팅 일본편. 도쿄에서 만난 일본 팬들과의 소중한 추억.',
 '["#오건우","#해외팬미팅","#일본","#도쿄"]', '팬미팅', 4100, 680, @admin_id,
 DATE_SUB(NOW(), INTERVAL 20 DAY), DATE_SUB(NOW(), INTERVAL 20 DAY)),

-- 비하인드
(UUID(), 'https://picsum.photos/seed/14/800/800', 'https://picsum.photos/seed/14/400/400',
 '화보 촬영 비하인드. 카메라 뒤에서 포착된 자연스러운 모습.',
 '["#오건우","#비하인드","#화보현장","#자연스럽"]', '비하인드', 2340, 345, @admin_id,
 DATE_SUB(NOW(), INTERVAL 6 DAY),  DATE_SUB(NOW(), INTERVAL 6 DAY)),

(UUID(), 'https://picsum.photos/seed/15/800/800', 'https://picsum.photos/seed/15/400/400',
 '대기실 비하인드 컷. 촬영 전 긴장을 푸는 편안한 일상.',
 '["#오건우","#비하인드","#대기실","#일상"]', '비하인드', 1870, 278, @admin_id,
 DATE_SUB(NOW(), INTERVAL 11 DAY), DATE_SUB(NOW(), INTERVAL 11 DAY)),

(UUID(), 'https://picsum.photos/seed/16/800/800', 'https://picsum.photos/seed/16/400/400',
 '스태프들과 함께한 비하인드. 현장에서 나누는 웃음과 유머.',
 '["#오건우","#비하인드","#스태프","#현장분위기"]', '비하인드', 1120, 178, @admin_id,
 DATE_SUB(NOW(), INTERVAL 15 DAY), DATE_SUB(NOW(), INTERVAL 15 DAY)),

(UUID(), 'https://picsum.photos/seed/17/800/800', 'https://picsum.photos/seed/17/400/400',
 '이동 중 비하인드. 차 안에서 포착된 솔직한 표정들.',
 '["#오건우","#비하인드","#이동중","#솔직"]', '비하인드', 890, 134, @admin_id,
 DATE_SUB(NOW(), INTERVAL 22 DAY), DATE_SUB(NOW(), INTERVAL 22 DAY)),

(UUID(), 'https://picsum.photos/seed/18/800/800', 'https://picsum.photos/seed/18/400/400',
 '연습실 비하인드. 완벽한 무대를 위한 땀 흘리는 연습 현장.',
 '["#오건우","#비하인드","#연습실","#노력"]', '비하인드', 1560, 245, @admin_id,
 DATE_SUB(NOW(), INTERVAL 25 DAY), DATE_SUB(NOW(), INTERVAL 25 DAY)),

(UUID(), 'https://picsum.photos/seed/19/800/800', 'https://picsum.photos/seed/19/400/400',
 '팬미팅 준비 비하인드. D-1 긴장 속에서도 여유를 잃지 않는 모습.',
 '["#오건우","#비하인드","#팬미팅준비","#D-1"]', '비하인드', 2100, 315, @admin_id,
 DATE_SUB(NOW(), INTERVAL 28 DAY), DATE_SUB(NOW(), INTERVAL 28 DAY)),

(UUID(), 'https://picsum.photos/seed/20/800/800', 'https://picsum.photos/seed/20/400/400',
 '공항 비하인드 스냅. 해외 일정 이동 중 포착된 공항 패션.',
 '["#오건우","#비하인드","#공항","#공항패션"]', '비하인드', 3400, 520, @admin_id,
 DATE_SUB(NOW(), INTERVAL 30 DAY), DATE_SUB(NOW(), INTERVAL 30 DAY));

SELECT CONCAT('이미지 시드 완료: ', ROW_COUNT(), '건 삽입') AS result;
