// Package mail sends plain text email over SMTP with the standard library only. Port 465 is implicit
// TLS; on any other port STARTTLS is required, and the certificate is always verified.
package mail

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"mime"
	"net"
	"net/mail"
	"net/smtp"
	"net/textproto"
	"strconv"
	"strings"
	"time"
)

// Config is the SMTP account. Secrets come from env only and are never logged.
type Config struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string
}

const timeout = 15 * time.Second

// Client sends mail. The zero value is not usable; use New.
type Client struct{ cfg Config }

// New returns a client for the account.
func New(cfg Config) *Client { return &Client{cfg: cfg} }

// Configured reports whether mail can be sent at all.
func (c *Client) Configured() bool { return c.cfg.Host != "" && c.cfg.From != "" }

// parseAddr parses one address and refuses line breaks, which would inject headers.
func parseAddr(s string) (*mail.Address, error) {
	if strings.ContainsAny(s, "\r\n") {
		return nil, errors.New("mail: line break in address")
	}
	return mail.ParseAddress(s)
}

// buildMessage makes the RFC 5322 message: UTF-8 subject, base64 text/plain body.
func buildMessage(from, to *mail.Address, subject, body string, now time.Time) ([]byte, error) {
	if strings.ContainsAny(subject, "\r\n") {
		return nil, errors.New("mail: line break in subject")
	}
	id := make([]byte, 16)
	if _, err := rand.Read(id); err != nil {
		return nil, err
	}
	domain := "localhost"
	if i := strings.LastIndex(from.Address, "@"); i >= 0 {
		domain = from.Address[i+1:]
	}
	var b strings.Builder
	h := func(k, v string) { b.WriteString(k + ": " + v + "\r\n") }
	h("From", from.String())
	h("To", (&mail.Address{Address: to.Address}).String())
	h("Subject", mime.QEncoding.Encode("utf-8", subject))
	h("Date", now.Format(time.RFC1123Z))
	h("Message-ID", "<"+hex.EncodeToString(id)+"@"+domain+">")
	h("MIME-Version", "1.0")
	h("Content-Type", "text/plain; charset=utf-8")
	h("Content-Transfer-Encoding", "base64")
	b.WriteString("\r\n")
	enc := base64.StdEncoding.EncodeToString([]byte(body))
	for len(enc) > 76 {
		b.WriteString(enc[:76] + "\r\n")
		enc = enc[76:]
	}
	b.WriteString(enc + "\r\n")
	return []byte(b.String()), nil
}

// Send delivers one message. Errors name the SMTP stage and code only, never an address or the body.
func (c *Client) Send(ctx context.Context, to, subject, body string) error {
	if !c.Configured() {
		return errors.New("mail: not configured")
	}
	from, err := parseAddr(c.cfg.From)
	if err != nil {
		return errors.New("mail: invalid from address")
	}
	rcpt, err := parseAddr(to)
	if err != nil {
		return errors.New("mail: invalid recipient address")
	}
	msg, err := buildMessage(from, rcpt, subject, body, time.Now())
	if err != nil {
		return err
	}

	dialCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	addr := net.JoinHostPort(c.cfg.Host, strconv.Itoa(c.cfg.Port))
	conn, err := (&net.Dialer{Timeout: timeout}).DialContext(dialCtx, "tcp", addr)
	if err != nil {
		return errors.New("mail: connect failed")
	}
	deadline := time.Now().Add(timeout)
	if d, ok := ctx.Deadline(); ok && d.Before(deadline) {
		deadline = d
	}
	_ = conn.SetDeadline(deadline)
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()
	defer conn.Close()

	tlsCfg := &tls.Config{ServerName: c.cfg.Host, MinVersion: tls.VersionTLS12}
	if c.cfg.Port == 465 {
		tc := tls.Client(conn, tlsCfg)
		if err := tc.HandshakeContext(dialCtx); err != nil {
			return errors.New("mail: tls handshake failed")
		}
		conn = tc
	}
	cl, err := smtp.NewClient(conn, c.cfg.Host)
	if err != nil {
		return stageErr("greeting", err)
	}
	defer cl.Close()
	if c.cfg.Port != 465 {
		if ok, _ := cl.Extension("STARTTLS"); !ok {
			return errors.New("mail: server does not offer STARTTLS")
		}
		if err := cl.StartTLS(tlsCfg); err != nil {
			return stageErr("starttls", err)
		}
	}
	if c.cfg.Username != "" {
		if err := cl.Auth(smtp.PlainAuth("", c.cfg.Username, c.cfg.Password, c.cfg.Host)); err != nil {
			return stageErr("auth", err)
		}
	}
	if err := cl.Mail(from.Address); err != nil {
		return stageErr("mail from", err)
	}
	if err := cl.Rcpt(rcpt.Address); err != nil {
		return stageErr("rcpt to", err)
	}
	w, err := cl.Data()
	if err != nil {
		return stageErr("data", err)
	}
	if _, err := w.Write(msg); err != nil {
		return stageErr("data", err)
	}
	if err := w.Close(); err != nil {
		return stageErr("data", err)
	}
	_ = cl.Quit() // the server already accepted the message: an error here must not cause a resend
	return nil
}

// stageErr keeps the SMTP reply code and drops the text, which can echo an address.
func stageErr(stage string, err error) error {
	var te *textproto.Error
	if errors.As(err, &te) {
		return fmt.Errorf("mail: %s rejected (%d)", stage, te.Code)
	}
	return fmt.Errorf("mail: %s failed", stage)
}
