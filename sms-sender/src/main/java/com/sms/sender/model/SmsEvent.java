package com.sms.sender.model;

public class SmsEvent {

    private String messageId;
    private String phoneNumber;
    private String message;
    private String userId;
    private String status;

    public SmsEvent() {
    }

    public SmsEvent(String messageId, String phoneNumber, String message, String userId, String status) {
        this.messageId = messageId;
        this.phoneNumber = phoneNumber;
        this.message = message;
        this.userId = userId;
        this.status = status;
    }

    public String getMessageId() {
        return messageId;
    }

    public void setMessageId(String messageId) {
        this.messageId = messageId;
    }

    public String getPhoneNumber() {
        return phoneNumber;
    }

    public void setPhoneNumber(String phoneNumber) {
        this.phoneNumber = phoneNumber;
    }

    public String getMessage() {
        return message;
    }

    public void setMessage(String message) {
        this.message = message;
    }

    public String getUserId() {
        return userId;
    }

    public void setUserId(String userId) {
        this.userId = userId;
    }

    public String getStatus() {
        return status;
    }

    public void setStatus(String status) {
        this.status = status;
    }
}
