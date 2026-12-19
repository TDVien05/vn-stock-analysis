package config

import (
	"fmt"
	"net/mail"
	"net/url"
)

// Mail is the outgoing SMTP account. Without SMTP_HOST no email is sent and the app runs as before.
// Port 465 is implicit TLS; any other port must offer STARTTLS.
type Mail struct {
	SMTPHost     string `envconfig:"SMTP_HOST"`
	SMTPPort     int    `envconfig:"SMTP_PORT" default:"587"`
	SMTPUsername string `envconfig:"SMTP_USERNAME"`
	SMTPPassword string `envconfig:"SMTP_PASSWORD"`
	SMTPFrom     string `envconfig:"SMTP_FROM"`
	// Base URL of the web app, for links in emails.
	AppBaseURL string `envconfig:"APP_BASE_URL" default:"http://localhost:3000"`
}

func (m Mail) validate() error {
	if u, err := url.Parse(m.AppBaseURL); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("APP_BASE_URL must be an http(s) URL")
	}
	if m.SMTPHost == "" {
		return nil
	}
	if m.SMTPPort < 1 || m.SMTPPort > 65535 {
		return fmt.Errorf("SMTP_PORT must be 1-65535")
	}
	if _, err := mail.ParseAddress(m.SMTPFrom); err != nil {
		return fmt.Errorf("SMTP_FROM must be an email address when SMTP_HOST is set")
	}
	return nil
}
