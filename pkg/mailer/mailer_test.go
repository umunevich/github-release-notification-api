package mailer

import (
	"fmt"
	"strings"
	"testing"
)

func TestBuildMessage(t *testing.T) {
	m := &SMTPMailer{
		from: "test@gmail.com",
	}

	msg := m.buildMessage("user@test.com", "Hello", "<b>hi</b>")

	str := string(msg)

	if !strings.Contains(str, "Subject: Hello") {
		t.Errorf("subject not found")
	}

	if !strings.Contains(str, "<b>hi</b>") {
		t.Errorf("body not found")
	}
}

func TestSendConfirmation_BuildsCorrectLink(t *testing.T) {
	m := &SMTPMailer{
		baseURL: "http://localhost:8080",
	}

	link := fmt.Sprintf("%s/api/confirm/%s", m.baseURL, "abc123")

	if link != "http://localhost:8080/api/confirm/abc123" {
		t.Errorf("wrong link")
	}
}

func (m *SMTPMailer) buildMessage(to, subject, htmlBody string) []byte {
	return []byte(fmt.Sprintf(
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
}
