package application

import (
	"context"
	"time"

	"stock-analysis/backend/internal/alert/domain"
)

// notificationLimit is how many notifications the list returns.
const notificationLimit = 50

func (s *Service) Notifications(ctx context.Context, userID string) ([]domain.Notification, int, error) {
	list, err := s.Repo.Notifications(ctx, userID, notificationLimit)
	if err != nil {
		return nil, 0, err
	}
	unread, err := s.Repo.UnreadCount(ctx, userID)
	return list, unread, err
}

func (s *Service) MarkRead(ctx context.Context, userID string, upTo time.Time) error {
	return s.Repo.MarkRead(ctx, userID, upTo)
}
