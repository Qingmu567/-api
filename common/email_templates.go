package common

import (
	"html"
	"strconv"
)

func emailShell(title, preheader, body string) string {
	return `<!doctype html>
<html lang="zh-CN">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width,initial-scale=1">
  <title>` + html.EscapeString(title) + `</title>
</head>
<body style="margin:0;padding:0;background:#f4f7fb;color:#1f2937;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI','PingFang SC','Microsoft YaHei',Arial,sans-serif;">
  <div style="display:none;max-height:0;overflow:hidden;opacity:0;">` + html.EscapeString(preheader) + `</div>
  <table role="presentation" width="100%" cellspacing="0" cellpadding="0" border="0" style="background:#f4f7fb;padding:32px 12px;">
    <tr><td align="center">
      <table role="presentation" width="100%" cellspacing="0" cellpadding="0" border="0" style="max-width:600px;background:#ffffff;border:1px solid #e5e7eb;border-radius:18px;overflow:hidden;box-shadow:0 8px 30px rgba(15,23,42,.08);">
        <tr><td style="background:linear-gradient(135deg,#2563eb,#4f46e5);padding:30px 36px;color:#ffffff;">
          <div style="font-size:13px;letter-spacing:2px;opacity:.85;text-transform:uppercase;">NEW API</div>
          <div style="font-size:25px;line-height:1.35;font-weight:700;margin-top:8px;">` + html.EscapeString(title) + `</div>
        </td></tr>
        <tr><td style="padding:34px 36px 30px;">` + body + `</td></tr>
        <tr><td style="padding:20px 36px;background:#f8fafc;border-top:1px solid #eef2f7;color:#94a3b8;font-size:12px;line-height:1.7;">
          此邮件由系统自动发送，请勿直接回复。<br>
          如果这不是您的操作，请忽略此邮件并及时检查账户安全。
        </td></tr>
      </table>
    </td></tr>
  </table>
</body>
</html>`
}

func BuildVerificationEmail(code string, validMinutes int) string {
	code = html.EscapeString(code)
	body := `<p style="margin:0 0 18px;font-size:16px;line-height:1.8;">您好！</p>
<p style="margin:0 0 24px;font-size:15px;line-height:1.8;color:#475569;">您正在注册或验证 New API 账户，请使用下面的验证码完成操作：</p>
<div style="margin:0 0 24px;padding:22px 18px;text-align:center;background:#eff6ff;border:1px solid #bfdbfe;border-radius:14px;">
  <div style="font-size:12px;letter-spacing:2px;color:#2563eb;margin-bottom:8px;">VERIFICATION CODE</div>
  <div style="font-size:36px;line-height:1.2;letter-spacing:10px;font-weight:800;color:#1d4ed8;font-family:Consolas,Monaco,monospace;">` + code + `</div>
</div>
<p style="margin:0 0 10px;font-size:14px;line-height:1.8;color:#64748b;">验证码有效期为 <strong style="color:#334155;">` + strconv.Itoa(validMinutes) + ` 分钟</strong>，请勿将验证码透露给任何人。</p>
<p style="margin:0;font-size:14px;line-height:1.8;color:#64748b;">如果您没有发起此操作，可以安全地忽略本邮件。</p>`
	return emailShell("邮箱验证码", "您的 New API 邮箱验证码已生成", body)
}

func BuildPasswordResetEmail(link string, validMinutes int) string {
	safeLink := html.EscapeString(link)
	body := `<p style="margin:0 0 18px;font-size:16px;line-height:1.8;">您好！</p>
<p style="margin:0 0 24px;font-size:15px;line-height:1.8;color:#475569;">我们收到了重置 New API 账户密码的请求。请点击下面的按钮继续：</p>
<div style="text-align:center;margin:0 0 24px;">
  <a href="` + safeLink + `" style="display:inline-block;padding:13px 28px;background:#2563eb;color:#ffffff;text-decoration:none;border-radius:10px;font-size:15px;font-weight:700;">重置密码</a>
</div>
<p style="margin:0 0 10px;font-size:13px;line-height:1.8;color:#64748b;">如果按钮无法点击，请复制下面的地址到浏览器打开：</p>
<p style="margin:0 0 20px;padding:12px 14px;background:#f8fafc;border:1px solid #e2e8f0;border-radius:8px;word-break:break-all;font-size:12px;line-height:1.6;color:#475569;">` + safeLink + `</p>
<p style="margin:0;font-size:14px;line-height:1.8;color:#64748b;">链接有效期为 <strong style="color:#334155;">` + strconv.Itoa(validMinutes) + ` 分钟</strong>。如果您没有发起此请求，请忽略本邮件。</p>`
	return emailShell("重置账户密码", "您收到了一封 New API 密码重置邮件", body)
}
