package com.sms.sender.model;

public class SmsRequest {

    private String phoneNumber;
    private String message;
    private String userId;
    public SmsRequest() {
    }

    public SmsRequest(String phoneNumber, String message, String userId) {
        this.phoneNumber = phoneNumber;
        this.message = message;
        this.userId = userId;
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
}
