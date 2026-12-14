// Package quiz chứa phần logic dùng chung: kết nối DB + các HTTP handler.
// Cả server local (cmd/server) lẫn Vercel functions (api/*.go) đều gọi vào đây.
package quiz

import (
	"context"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	pool    *pgxpool.Pool
	poolErr error
	once    sync.Once
)

// DB trả về connection pool dùng chung.
//
// Tạo pool đúng 1 lần (sync.Once) rồi tái sử dụng. Trên Vercel, instance
// của function có thể được giữ "ấm" giữa các request, nên biến global này
// giúp khỏi phải mở kết nối mới mỗi lần.
func DB(ctx context.Context) (*pgxpool.Pool, error) {
	once.Do(func() {
		url := os.Getenv("DATABASE_URL")
		if url == "" {
			poolErr = fmt.Errorf("chưa set biến môi trường DATABASE_URL")
			return
		}
		cfg, err := pgxpool.ParseConfig(url)
		if err != nil {
			poolErr = fmt.Errorf("DATABASE_URL không hợp lệ: %w", err)
			return
		}
		// Serverless: giữ ít connection thôi, Postgres free tier giới hạn số kết nối.
		cfg.MaxConns = 4
		cfg.MaxConnIdleTime = 30 * time.Second
		// Neon "-pooler" URL đi qua PgBouncer: không dùng được prepared statement
		// có tên (pgx mặc định cache chúng) -> chuyển sang chế độ Exec.
		cfg.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeExec

		ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		pool, poolErr = pgxpool.NewWithConfig(ctx, cfg)
		if poolErr == nil {
			poolErr = pool.Ping(ctx)
		}
	})
	return pool, poolErr
}
