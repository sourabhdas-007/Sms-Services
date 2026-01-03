package service

import (
	"context"
	"testing"
	"time"

	"github.com/sms-store/internal/model"
)

type MockRepository struct {
	SaveFunc          func(ctx context.Context, message *model.SmsMessage) error
	FindByUserIDFunc  func(ctx context.Context, userID string) ([]model.SmsMessage, error)
	CountByUserIDFunc func(ctx context.Context, userID string) (int64, error)
}

func (m *MockRepository) Save(ctx context.Context, message *model.SmsMessage) error {
	if m.SaveFunc != nil {
		return m.SaveFunc(ctx, message)
	}
	return nil
}

func (m *MockRepository) FindByUserID(ctx context.Context, userID string) ([]model.SmsMessage, error) {
	if m.FindByUserIDFunc != nil {
		return m.FindByUserIDFunc(ctx, userID)
	}
	return []model.SmsMessage{}, nil
}

func (m *MockRepository) CountByUserID(ctx context.Context, userID string) (int64, error) {
	if m.CountByUserIDFunc != nil {
		return m.CountByUserIDFunc(ctx, userID)
	}
	return 0, nil
}

func TestStoreSmsEvent(t *testing.T) {
	mockRepo := &MockRepository{
		SaveFunc: func(ctx context.Context, message *model.SmsMessage) error {
			// Verify message fields
			if message.MessageID != "test-msg-123" {
				t.Errorf("Expected messageID 'test-msg-123', got '%s'", message.MessageID)
			}
			if message.UserID != "user123" {
				t.Errorf("Expected userID 'user123', got '%s'", message.UserID)
			}
			if message.Status != "SUCCESS" {
				t.Errorf("Expected status 'SUCCESS', got '%s'", message.Status)
			}
			return nil
		},
	}

	service := &SmsService{
		repository: mockRepo,
	}

	event := &model.SmsEvent{
		MessageID:   "test-msg-123",
		PhoneNumber: "+1234567890",
		Message:     "Test message",
		UserID:      "user123",
		Status:      "SUCCESS",
		Timestamp:   time.Now().Format(time.RFC3339),
	}

	err := service.StoreSmsEvent(event)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
}

func TestGetUserMessages(t *testing.T) {
	expectedMessages := []model.SmsMessage{
		{
			MessageID:   "msg1",
			PhoneNumber: "+1234567890",
			Message:     "Message 1",
			UserID:      "user123",
			Status:      "SUCCESS",
			Timestamp:   time.Now(),
		},
		{
			MessageID:   "msg2",
			PhoneNumber: "+1234567890",
			Message:     "Message 2",
			UserID:      "user123",
			Status:      "SUCCESS",
			Timestamp:   time.Now(),
		},
	}

	mockRepo := &MockRepository{
		FindByUserIDFunc: func(ctx context.Context, userID string) ([]model.SmsMessage, error) {
			if userID != "user123" {
				t.Errorf("Expected userID 'user123', got '%s'", userID)
			}
			return expectedMessages, nil
		},
	}

	service := &SmsService{
		repository: mockRepo,
	}

	response, err := service.GetUserMessages("user123")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if response.UserID != "user123" {
		t.Errorf("Expected userID 'user123', got '%s'", response.UserID)
	}

	if response.TotalCount != 2 {
		t.Errorf("Expected totalCount 2, got %d", response.TotalCount)
	}

	if len(response.Messages) != 2 {
		t.Errorf("Expected 2 messages, got %d", len(response.Messages))
	}
}

func TestGetUserMessages_Empty(t *testing.T) {
	mockRepo := &MockRepository{
		FindByUserIDFunc: func(ctx context.Context, userID string) ([]model.SmsMessage, error) {
			return nil, nil
		},
	}

	service := &SmsService{
		repository: mockRepo,
	}

	response, err := service.GetUserMessages("user456")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if response.TotalCount != 0 {
		t.Errorf("Expected totalCount 0, got %d", response.TotalCount)
	}

	if len(response.Messages) != 0 {
		t.Errorf("Expected 0 messages, got %d", len(response.Messages))
	}
}
