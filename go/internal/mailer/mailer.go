// Package mailer sends the email verification codes the auth flow needs.
package mailer

import (
	"crypto/tls"
	"fmt"
	"net"
	"net/smtp"
	"strconv"
	"strings"
)

// Mailer sends plain-text codes. Empty Host means "not configured": every
// send fails, which the handler reports as 邮件发送失败, 请稍后重试 exactly
// like a broken SMTP server would.
type Mailer struct {
	Host string
	Port int
	User string
	Pass string
	From string
}

// SendCode delivers the 6-digit code.
func (m *Mailer) SendCode(to, code, purpose string) error {
	if m.Host == "" || m.From == "" {
		return fmt.Errorf("smtp not configured")
	}
	subject := "风铃分享库 验证码"
	if purpose == "reset" {
		subject = "风铃分享库 找回密码验证码"
	}
	body := strings.Join([]string{
		"To: " + to,
		"From: " + m.From,
		"Subject: " + subject,
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=UTF-8",
		"",
		"你的验证码是: " + code,
		"5 分钟内有效, 请勿泄露给他人。",
	}, "\r\n")

	addr := net.JoinHostPort(m.Host, strconv.Itoa(m.Port))
	var auth smtp.Auth
	if m.User != "" {
		auth = smtp.PlainAuth("", m.User, m.Pass, m.Host)
	}
	// shortcut: implicit TLS (port 465) is unsupported; use 587/25 with
	// STARTTLS. Add a tls.Dial path if the production relay requires 465.
	if m.Port == 465 {
		return m.sendImplicitTLS(addr, auth, to, []byte(body))
	}
	return smtp.SendMail(addr, auth, m.From, []string{to}, []byte(body))
}

func (m *Mailer) sendImplicitTLS(addr string, auth smtp.Auth, to string, msg []byte) error {
	conn, err := tls.Dial("tcp", addr, &tls.Config{ServerName: m.Host, MinVersion: tls.VersionTLS12})
	if err != nil {
		return err
	}
	c, err := smtp.NewClient(conn, m.Host)
	if err != nil {
		conn.Close()
		return err
	}
	defer c.Close()
	if auth != nil {
		if err := c.Auth(auth); err != nil {
			return err
		}
	}
	if err := c.Mail(m.From); err != nil {
		return err
	}
	if err := c.Rcpt(to); err != nil {
		return err
	}
	w, err := c.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write(msg); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return c.Quit()
}
