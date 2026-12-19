package mail

import (
	"bufio"
	"context"
	"encoding/base64"
	"mime"
	"net"
	"net/mail"
	"strconv"
	"strings"
	"testing"
	"time"
)

func addr(t *testing.T, s string) *mail.Address {
	t.Helper()
	a, err := mail.ParseAddress(s)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func TestBuildMessage(t *testing.T) {
	msg, err := buildMessage(addr(t, "Stock <noreply@example.com>"), addr(t, "Vien <u@example.org>"),
		"Cảnh báo: FPT", "Xin chào\nThông tin chỉ mang tính tham khảo."+strings.Repeat(" x", 100), time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	m, err := mail.ReadMessage(strings.NewReader(string(msg)))
	if err != nil {
		t.Fatal(err)
	}
	subj, _ := (&mime.WordDecoder{}).DecodeHeader(m.Header.Get("Subject"))
	if subj != "Cảnh báo: FPT" || strings.ContainsAny(m.Header.Get("Subject"), "ả") {
		t.Fatalf("subject %q", m.Header.Get("Subject"))
	}
	if m.Header.Get("To") != "<u@example.org>" || !strings.Contains(m.Header.Get("From"), "noreply@example.com") {
		t.Fatalf("to %q from %q", m.Header.Get("To"), m.Header.Get("From"))
	}
	for _, h := range []string{"Date", "Message-ID", "MIME-Version"} {
		if m.Header.Get(h) == "" {
			t.Errorf("no %s", h)
		}
	}
	if !strings.Contains(m.Header.Get("Content-Type"), "charset=utf-8") {
		t.Fatalf("content-type %q", m.Header.Get("Content-Type"))
	}
	var raw strings.Builder
	sc := bufio.NewScanner(m.Body)
	for sc.Scan() {
		if len(sc.Text()) > 76 {
			t.Fatalf("line of %d chars", len(sc.Text()))
		}
		raw.WriteString(sc.Text())
	}
	body, err := base64.StdEncoding.DecodeString(raw.String())
	if err != nil || !strings.HasPrefix(string(body), "Xin chào\nThông tin") {
		t.Fatalf("%q %v", body, err)
	}
}

func TestRejectsHeaderInjection(t *testing.T) {
	c := New(Config{Host: "127.0.0.1", Port: 1, From: "a@example.com"})
	for _, tc := range []struct{ to, subject string }{
		{"u@example.org\r\nBcc: x@example.net", "s"},
		{"u@example.org\nBcc: x@example.net", "s"},
		{"u@example.org", "s\r\nBcc: x@example.net"},
		{"not an address", "s"},
	} {
		if err := c.Send(context.Background(), tc.to, tc.subject, "b"); err == nil || strings.Contains(err.Error(), "connect") {
			t.Errorf("%q %q: %v", tc.to, tc.subject, err)
		}
	}
	if err := New(Config{Host: "h", From: "bad\r\nBcc: x@y.z"}).Send(context.Background(), "u@example.org", "s", "b"); err == nil {
		t.Error("injected from accepted")
	}
}

func TestConfigured(t *testing.T) {
	for cfg, want := range map[Config]bool{{}: false, {Host: "h"}: false, {From: "a@b.c"}: false, {Host: "h", From: "a@b.c"}: true} {
		if New(cfg).Configured() != want {
			t.Errorf("%+v", cfg)
		}
	}
}

// A server that does not offer STARTTLS must be refused before credentials or mail are sent.
func TestRefusesServerWithoutStartTLS(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	seen := make(chan string, 16)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		conn.Write([]byte("220 test ESMTP\r\n"))
		sc := bufio.NewScanner(conn)
		for sc.Scan() {
			line := sc.Text()
			seen <- line
			switch {
			case strings.HasPrefix(line, "EHLO"):
				conn.Write([]byte("250-test\r\n250 AUTH PLAIN\r\n"))
			case strings.HasPrefix(line, "QUIT"):
				conn.Write([]byte("221 bye\r\n"))
				return
			default:
				conn.Write([]byte("250 ok\r\n"))
			}
		}
	}()
	port := ln.Addr().(*net.TCPAddr).Port
	c := New(Config{Host: "127.0.0.1", Port: port, Username: "u", Password: "secret-pass", From: "a@example.com"})
	err = c.Send(context.Background(), "u@example.org", "s", "b")
	if err == nil || !strings.Contains(err.Error(), "STARTTLS") {
		t.Fatalf("got %v (port %s)", err, strconv.Itoa(port))
	}
	close(seen)
	for line := range seen {
		if strings.HasPrefix(line, "AUTH") || strings.HasPrefix(line, "MAIL") || strings.HasPrefix(line, "DATA") {
			t.Fatalf("client went on after refusing: %q", line)
		}
	}
}
