package application

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"stock-analysis/backend/internal/alert/domain"
)

const (
	emailBatch   = 20
	emailTries   = 3
	emailMaxAge  = 24 * time.Hour // an older pending email is stale and is never sent
	disclaimerVI = "Thông tin chỉ mang tính tham khảo, không phải khuyến nghị đầu tư."
	disclaimerEN = "For information only, not investment advice."
)

// DeliverEmails sends the pending emails of fired alerts. It does nothing when no mailer is configured. A
// failed send goes back to pending until emailTries attempts are used, then the email is marked failed.
// Addresses and bodies are never logged.
func (s *Service) DeliverEmails(ctx context.Context) error {
	if !s.Mailer.Configured() {
		return nil
	}
	list, err := s.Repo.ClaimEmails(ctx, s.Now().Add(-emailMaxAge), emailBatch)
	if err != nil {
		return err
	}
	for _, n := range list {
		state := "sent"
		if err := s.send(ctx, n); err != nil {
			state = "pending"
			if n.EmailTries >= emailTries {
				state = "failed"
			}
			s.Log.Warn("alert email failed", "notification_id", n.ID, "tries", n.EmailTries, "state", state, "err", err)
		}
		// Finish even when ctx ended, or the email stays "sending" forever.
		if err := s.Repo.FinishEmail(context.WithoutCancel(ctx), n.ID, state); err != nil {
			s.Log.Error("alert email state not saved", "notification_id", n.ID, "err", err)
		}
	}
	return nil
}

func (s *Service) send(ctx context.Context, n domain.Notification) error {
	to, err := s.Contacts.Email(ctx, n.UserID)
	if err != nil {
		return err
	}
	subject, body := emailText(n, s.Cfg.AppURL)
	return s.Mailer.Send(ctx, to, subject, body)
}

func num(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

// emailText writes the subject and plain text body in the notification's locale.
func emailText(n domain.Notification, appURL string) (subject, body string) {
	en := n.Locale == "en"
	var what string
	switch n.Kind {
	case domain.PriceAbove:
		what = fmt.Sprintf("%s reached %s (alert: at or above %s, thousand VND)", n.Symbol, num(n.Value), num(n.Threshold))
		if !en {
			what = fmt.Sprintf("%s đạt %s (cảnh báo: từ %s trở lên, nghìn đồng)", n.Symbol, num(n.Value), num(n.Threshold))
		}
	case domain.PriceBelow:
		what = fmt.Sprintf("%s fell to %s (alert: at or below %s, thousand VND)", n.Symbol, num(n.Value), num(n.Threshold))
		if !en {
			what = fmt.Sprintf("%s xuống %s (cảnh báo: từ %s trở xuống, nghìn đồng)", n.Symbol, num(n.Value), num(n.Threshold))
		}
	case domain.VolumeSpike:
		what = fmt.Sprintf("%s volume is %.1fx the 20-day average (alert: %sx)", n.Symbol, n.Value, num(n.Threshold))
		if !en {
			what = fmt.Sprintf("%s có khối lượng gấp %.1f lần trung bình 20 phiên (cảnh báo: %s lần)", n.Symbol, n.Value, num(n.Threshold))
		}
	default:
		what = fmt.Sprintf("%s: %s", n.Symbol, n.Title)
	}
	subject = what
	if en {
		subject = "Alert: " + what
	} else {
		subject = "Cảnh báo: " + what
	}
	// A title or symbol never carries line breaks into the subject (the mailer rejects them anyway).
	subject = strings.Join(strings.Fields(subject), " ")
	lines := []string{what}
	if n.Kind == domain.News && n.URL != "" {
		lines = append(lines, n.URL)
	}
	app := strings.TrimRight(appURL, "/") + "/alerts"
	if en {
		lines = append(lines, "", "Open the app: "+app, "", disclaimerEN)
	} else {
		lines = append(lines, "", "Mở ứng dụng: "+app, "", disclaimerVI)
	}
	return subject, strings.Join(lines, "\n") + "\n"
}
