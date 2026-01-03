package service

import (
	"context"
	// "log"
	"time"

	"github.com/sms-store/internal/model"
	"github.com/sms-store/internal/repository"
)

type SmsService struct {
	repository repository.SmsRepositoryInterface
}


func NewSmsService(repository *repository.SmsRepository) *SmsService {
	return &SmsService{
		repository: repository,
	}
}
func (s *SmsService) StoreSmsEvent(event *model.SmsEvent) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	timestamp, err := time.Parse(time.RFC3339, event.Timestamp)
	if err != nil {
		// log.Printf("Error parsing timestamp, using current time: %v", err)
		timestamp = time.Now()
	}
	message := &model.SmsMessage{
		MessageID:   event.MessageID,
		PhoneNumber: event.PhoneNumber,
		Message:     event.Message,
		UserID:      event.UserID,
		Status:      event.Status,
		Timestamp:   timestamp,
	}

	return s.repository.Save(ctx, message)
}

func (s *SmsService) GetUserMessages(userID string) (*model.UserMessagesResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	messages, err := s.repository.FindByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if messages == nil {
		messages = []model.SmsMessage{}
	}

	response := &model.UserMessagesResponse{
		UserID:     userID,
		Messages:   messages,
		TotalCount: len(messages),
	}

	return response, nil
}
