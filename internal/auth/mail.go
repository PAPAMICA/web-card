package auth

import (
	"fmt"
	"net/smtp"
	"strings"
)

type Mailer struct {
	Host     string
	Port     int
	User     string
	Password string
	From     string
	FromName string
}

func (m *Mailer) Configured() bool {
	return m.Host != "" && m.From != ""
}

func (m *Mailer) Send(to, subject, body string) error {
	if !m.Configured() {
		return fmt.Errorf("SMTP non configuré")
	}
	addr := fmt.Sprintf("%s:%d", m.Host, m.Port)
	from := m.From
	if m.FromName != "" {
		from = fmt.Sprintf("%s <%s>", m.FromName, m.From)
	}
	msg := strings.Join([]string{
		"From: " + from,
		"To: " + to,
		"Subject: " + subject,
		"MIME-Version: 1.0",
		"Content-Type: text/html; charset=UTF-8",
		"",
		body,
	}, "\r\n")

	var auth smtp.Auth
	if m.User != "" {
		auth = smtp.PlainAuth("", m.User, m.Password, m.Host)
	}
	return smtp.SendMail(addr, auth, m.From, []string{to}, []byte(msg))
}