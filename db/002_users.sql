-- 002: users + lộ trình học + tiến độ + lịch sử làm quiz
-- Chạy SAU aws_saa_c03.sql. File này chỉ THÊM bảng, không xóa gì, chạy lại nhiều lần vẫn an toàn.
--   psql "$DATABASE_URL" -f db/002_users.sql

BEGIN;

CREATE TABLE IF NOT EXISTS users (
  id             serial PRIMARY KEY,
  email          text UNIQUE NOT NULL,
  name           text NOT NULL,
  password_hash  text NOT NULL,                       -- bcrypt, không lưu password thô
  status         text NOT NULL DEFAULT 'pending'
                 CHECK (status IN ('pending', 'approved', 'rejected')),
  goal           text,                                -- mục tiêu / lý do đăng ký
  exam_date      date,                                -- ngày dự kiến thi
  created_at     timestamptz NOT NULL DEFAULT now(),
  approved_at    timestamptz
);

-- Lộ trình: mỗi bước = đọc 1 tài liệu (nối với documents qua slug để
-- import lại aws_saa_c03.sql không làm hỏng bảng này).
CREATE TABLE IF NOT EXISTS learning_path_steps (
  id             int PRIMARY KEY,
  week           int NOT NULL,
  sort_order     int NOT NULL,
  title          text NOT NULL,
  document_slug  text NOT NULL,
  est_hours      int
);

CREATE TABLE IF NOT EXISTS user_progress (
  user_id       int NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  step_id       int NOT NULL REFERENCES learning_path_steps(id) ON DELETE CASCADE,
  completed_at  timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (user_id, step_id)
);

CREATE TABLE IF NOT EXISTS quiz_attempts (
  id           bigserial PRIMARY KEY,
  user_id      int NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  question_id  int NOT NULL,
  answer       text NOT NULL,
  is_correct   boolean NOT NULL,
  created_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS quiz_attempts_user ON quiz_attempts(user_id, created_at DESC);

INSERT INTO learning_path_steps (id, week, sort_order, title, document_slug, est_hours) VALUES
  ( 1, 1, 1, 'Tổng quan AWS & đề thi SAA-C03',              '00-tong-quan-overview',       3),
  ( 2, 1, 2, 'Well-Architected, Shared Responsibility, Global Infra', 'A-nen-tang-kien-truc', 6),
  ( 3, 2, 1, 'Bảo mật & compliance (30% đề thi)',            'B-bao-mat-compliance',        8),
  ( 4, 2, 2, 'Security services chi tiết',                   '05-security-services',        5),
  ( 5, 3, 1, 'Kiến trúc web app: compute, ELB, Auto Scaling', 'C-kien-truc-web-app',        6),
  ( 6, 3, 2, 'Compute services',                             '01-compute-services',         4),
  ( 7, 3, 3, 'Networking services (VPC, Route 53, CloudFront)', '04-networking-services',   5),
  ( 8, 4, 1, 'Kiến trúc lưu trữ: S3, EBS, EFS, FSx',          'D-kien-truc-luu-tru',         4),
  ( 9, 4, 2, 'Storage services',                             '02-storage-services',         4),
  (10, 4, 3, 'Kiến trúc database: RDS, Aurora, DynamoDB',     'E-kien-truc-database',        5),
  (11, 4, 4, 'Database services',                            '03-database-services',        4),
  (12, 5, 1, 'Application integration (SQS, SNS, EventBridge)', '07-application-integration', 3),
  (13, 5, 2, 'Management & governance',                      '06-management-governance',    2),
  (14, 5, 3, 'Analytics, migration, ML & dịch vụ khác',       '09-analytics-bigdata',        2),
  (15, 5, 4, 'Kịch bản thi thực tế',                          'K-kich-ban-thi',              2),
  (16, 5, 5, 'Quyết định nhanh',                              'L-quyet-dinh-nhanh',          3),
  (17, 5, 6, 'Architecture diagrams',                        'P-architecture-diagrams',     3),
  (18, 6, 1, 'Keywords mapping',                             'M-keywords-mapping',          2),
  (19, 6, 2, 'So sánh dịch vụ',                               'Q-service-comparisons',       4),
  (20, 6, 3, 'Performance benchmarks',                       'R-performance-benchmarks',    2),
  (21, 6, 4, 'Đề thi thử 65 câu (làm trong tab Quiz)',        'S-practice-exam',             3)
ON CONFLICT (id) DO UPDATE SET
  week = EXCLUDED.week, sort_order = EXCLUDED.sort_order, title = EXCLUDED.title,
  document_slug = EXCLUDED.document_slug, est_hours = EXCLUDED.est_hours;

COMMIT;
