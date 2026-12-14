package quiz

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"html"
	"log"
	"net/http"
	"os"
	"time"
)

// notifyAdmin gửi mail báo có người đăng ký mới, qua Resend (resend.com).
//
// Env:
//
//	RESEND_API_KEY  key của Resend. Để trống thì chỉ in ra log (tiện khi dev local).
//	ADMIN_EMAIL     mail của bro, nơi nhận thông báo.
//	MAIL_FROM       mặc định "AWS SAA Quiz <onboarding@resend.dev>". Chưa verify domain
//	                thì Resend chỉ cho gửi tới đúng email chủ tài khoản Resend, mà
//	                trường hợp này mình chỉ gửi cho admin nên vẫn đủ dùng.
func notifyAdmin(ctx context.Context, u registerInput, userID int) error {
	approveSQL := fmt.Sprintf("UPDATE users SET status = 'approved', approved_at = now() WHERE id = %d;", userID)
	rejectSQL := fmt.Sprintf("UPDATE users SET status = 'rejected' WHERE id = %d;", userID)

	key, to := os.Getenv("RESEND_API_KEY"), os.Getenv("ADMIN_EMAIL")
	if key == "" || to == "" {
		log.Printf("[mail] chưa cấu hình RESEND_API_KEY/ADMIN_EMAIL, bỏ qua gửi mail. Duyệt bằng:\n  %s", approveSQL)
		return nil
	}
	from := os.Getenv("MAIL_FROM")
	if from == "" {
		from = "AWS SAA Quiz <onboarding@resend.dev>"
	}

	e := html.EscapeString
	body := fmt.Sprintf(`
<h2>Có người đăng ký mới 🎉</h2>
<table cellpadding="4">
  <tr><td><b>ID</b></td><td>%d</td></tr>
  <tr><td><b>Tên</b></td><td>%s</td></tr>
  <tr><td><b>Email</b></td><td>%s</td></tr>
  <tr><td><b>Mục tiêu</b></td><td>%s</td></tr>
  <tr><td><b>Ngày thi dự kiến</b></td><td>%s</td></tr>
</table>
<p>Duyệt: chạy trong Neon SQL Editor</p>
<pre style="background:#f4f4f4;padding:8px">%s</pre>
<p>Từ chối:</p>
<pre style="background:#f4f4f4;padding:8px">%s</pre>`,
		userID, e(u.Name), e(u.Email), e(u.Goal), e(u.ExamDate), approveSQL, rejectSQL)

	payload, _ := json.Marshal(map[string]any{
		"from":     from,
		"to":       []string{to},
		"subject":  "[AWS SAA Quiz] Đăng ký mới: " + u.Name,
		"html":     body,
		"reply_to": u.Email,
	})

	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.resend.com/emails", bytes.NewReader(payload))
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 {
		var b bytes.Buffer
		_, _ = b.ReadFrom(res.Body)
		return fmt.Errorf("resend %d: %s", res.StatusCode, b.String())
	}
	return nil
}
