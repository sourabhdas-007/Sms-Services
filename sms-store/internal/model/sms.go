package model

import (
	"time"
)

type SmsMessage struct {
	MessageID   string    `json:"messageId" bson:"messageId"`
	PhoneNumber string    `json:"phoneNumber" bson:"phoneNumber"`
	Message     string    `json:"message" bson:"message"`
	UserID      string    `json:"userId" bson:"userId"`
	Status      string    `json:"status" bson:"status"`
	Timestamp   time.Time `json:"timestamp" bson:"timestamp"`
}

type SmsEvent struct {
	MessageID   string `json:"messageId"`
	PhoneNumber string `json:"phoneNumber"`
	Message     string `json:"message"`
	UserID      string `json:"userId"`
	Status      string `json:"status"`
	Timestamp   string `json:"timestamp"`
}
type UserMessagesResponse struct {
	UserID     string       `json:"userId"`
	Messages   []SmsMessage `json:"messages"`
	TotalCount int          `json:"totalCount"`
}
