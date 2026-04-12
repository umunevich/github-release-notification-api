package mailer

import (
	"fmt"
	"net/smtp"

	"github.com/umunevich/github-release-notification-api/pkg/logger"
)

type SMTPMailer struct {
	host     string
	port     int
	username string
	password string
	from     string
	baseURL  string
	logger   logger.ZapLogger
}

func NewSMTP(
	host string,
	port int,
	username, password, from, baseURL string,
	logger logger.ZapLogger,
) *SMTPMailer {
	return &SMTPMailer{
		host:     host,
		port:     port,
		username: username,
		password: password,
		from:     from,
		baseURL:  baseURL,
		logger:   logger,
	}
}

func (m *SMTPMailer) SendConfirmation(email, token string) error {
	link := fmt.Sprintf("%s/api/confirm/%s", m.baseURL, token)

	subject := "Confirm your subscription"
	body := fmt.Sprintf(`
		<h2>Confirm your subscription</h2>
		<p>Click the link below to confirm:</p>
		<a href="%s">%s</a>
	`, link, link)

	return m.send(email, subject, body)
}

func (m *SMTPMailer) SendRelease(email, repo, tag string) error {
	subject := fmt.Sprintf("New release: %s", repo)
	body := fmt.Sprintf(`
		<h2>New release available</h2>
		<p>Repository: <b>%s</b></p>
		<p>New tag: <b>%s</b></p>
	`, repo, tag)

	return m.send(email, subject, body)
}

func (m *SMTPMailer) send(to, subject, htmlBody string) error {
	addr := fmt.Sprintf("%s:%d", m.host, m.port)

	auth := smtp.PlainAuth("", m.username, m.password, m.host)

	msg := []byte(fmt.Sprintf(
		"From: %s\r\n"+
			"To: %s\r\n"+
			"Subject: %s\r\n"+
			"MIME-Version: 1.0\r\n"+
			"Content-Type: text/html; charset=\"UTF-8\"\r\n\r\n"+
			"%s",
		m.from,
		to,
		subject,
		htmlBody,
	))

	err := smtp.SendMail(addr, auth, m.from, []string{to}, msg)
	if err != nil {
		m.logger.Error("failed to send email",
			logger.String("to", to),
			logger.String("subject", subject),
			logger.Err(err),
		)
		return err
	}

	m.logger.Info("email sent",
		logger.String("to", to),
		logger.String("subject", subject),
	)

	return nil
}
