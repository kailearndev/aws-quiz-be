# aws-quiz-be

Backend **Go + PostgreSQL** cho app ôn thi AWS SAA-C03, chạy serverless trên Vercel.
Frontend: [aws-quiz-web](https://github.com/kailearndev/aws-quiz-web). Dữ liệu từ [vntechies/aws-saa-c03](https://github.com/vntechies/aws-saa-c03).

## Cấu trúc

```
api/            Vercel Go functions, mỗi file = 1 endpoint
pkg/quiz/       Logic dùng chung (local + Vercel)
  db.go         Connection pool (pgx), tương thích Neon pooler
  auth.go       Đăng ký / đăng nhập (bcrypt + JWT trong cookie HttpOnly)
  mail.go       Gửi mail báo admin qua Resend
  path.go       Lộ trình học, tiến độ, đọc tài liệu
  handlers.go   Quiz + tìm kiếm
cmd/server/     HTTP server chạy local
db/
  aws_saa_c03.sql   Tài liệu + câu hỏi (DROP & tạo lại 4 bảng nội dung)
  002_users.sql     users, learning_path_steps, user_progress, quiz_attempts (chỉ thêm, chạy lại an toàn)
```

## API

Trừ `register` và `login`, mọi endpoint đều cần đăng nhập (cookie `saa_token`).

| Method | Path | Body / Query |
|---|---|---|
| POST | `/api/register` | `{email, name, password, goal?, exam_date?}` |
| POST | `/api/login` | `{email, password}` |
| POST | `/api/logout` | |
| GET | `/api/me` | user + lộ trình + thống kê quiz |
| POST | `/api/progress` | `{step_id, done}` |
| GET | `/api/doc` | `?slug=A-nen-tang-kien-truc` |
| GET | `/api/random` | `?n=10&domain=DOMAIN 1` |
| POST | `/api/check` | `{question_id, answer}` |
| GET | `/api/search` | `?q=multi-az` |

## Luồng duyệt user

1. User đăng ký → `status = 'pending'` → mail báo về `ADMIN_EMAIL`, kèm sẵn câu SQL để duyệt.
2. Admin mở Neon SQL Editor rồi chạy:
   ```sql
   -- xem ai đang chờ duyệt
   SELECT id, name, email, goal, exam_date, created_at FROM users WHERE status = 'pending';
   -- duyệt
   UPDATE users SET status = 'approved', approved_at = now() WHERE id = 1;
   -- từ chối / thu hồi (có hiệu lực ngay, kể cả user đang đăng nhập)
   UPDATE users SET status = 'rejected' WHERE id = 1;
   ```
3. Sau khi được duyệt, user mới đăng nhập được.

## Biến môi trường

| Tên | Ghi chú |
|---|---|
| `DATABASE_URL` | Connection string Postgres (Neon: dùng URL `-pooler`) |
| `AUTH_SECRET` | Chuỗi ngẫu nhiên ≥ 32 ký tự: `openssl rand -hex 32` |
| `RESEND_API_KEY` | Key từ resend.com. Để trống thì không gửi mail, chỉ in log |
| `ADMIN_EMAIL` | Mail nhận thông báo. Khi chưa verify domain trên Resend, phải là email đã dùng đăng ký Resend |
| `MAIL_FROM` | Không bắt buộc, mặc định `onboarding@resend.dev` |

## Chạy local

```bash
cp .env.example .env     # điền AUTH_SECRET
make db                  # Postgres :5432, tự import cả 2 file SQL
make run                 # API ở http://localhost:8080/api
```

## Setup DB trên Neon

```bash
psql "$DATABASE_URL" -f db/aws_saa_c03.sql   # lần đầu
psql "$DATABASE_URL" -f db/002_users.sql     # bảng users + lộ trình
```
Chưa cài `psql` thì chạy qua Docker: `docker run --rm -i postgres:16-alpine psql "$DATABASE_URL" < db/002_users.sql`

## Deploy Vercel

1. Import repo này vào Vercel (Framework: **Other**, không cần `vercel.json`: Vercel tự nhận các file `.go` trong `api/`).
2. Thêm các biến môi trường ở bảng trên.
3. Deploy. Domain dạng `https://aws-quiz-be.vercel.app` → điền domain này vào `vercel.json` của repo web.
