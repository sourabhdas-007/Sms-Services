package repository

import (
	"context"

	"github.com/sms-store/internal/model"
)

type SmsRepositoryInterface interface {
	Save(ctx context.Context, message *model.SmsMessage) error
	FindByUserID(ctx context.Context, userID string) ([]model.SmsMessage, error)
	CountByUserID(ctx context.Context, userID string) (int64, error)
}
