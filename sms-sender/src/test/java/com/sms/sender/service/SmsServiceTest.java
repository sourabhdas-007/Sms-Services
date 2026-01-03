package com.sms.sender.service;

import com.sms.sender.model.SmsEvent;
import com.sms.sender.model.SmsRequest;
import com.sms.sender.model.SmsResponse;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.mockito.InjectMocks;
import org.mockito.Mock;
import org.mockito.MockitoAnnotations;

import static org.junit.jupiter.api.Assertions.*;
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.ArgumentMatchers.anyString;
import static org.mockito.Mockito.*;

class SmsServiceTest {
    @Mock
    private BlockListService blockListService;
    @Mock
    private SmsVendorService smsVendorService;
    @Mock
    private KafkaProducerService kafkaProducerService;
    @InjectMocks
    private SmsService smsService;
    @BeforeEach
    void setUp() {
        MockitoAnnotations.openMocks(this);
    }
    @Test
    void testSendSms_Success() {
        // Arrange
        SmsRequest request = new SmsRequest("+1234567890", "Test message", "user123");
        when(blockListService.isBlocked(anyString())).thenReturn(false);
        when(smsVendorService.sendSms(anyString(), anyString())).thenReturn("SUCCESS");

        // Act
        SmsResponse response = smsService.sendSms(request);

        // Assert
        assertTrue(response.isSuccess());
        assertEquals("SMS sent successfully", response.getMessage());
        assertEquals("SUCCESS", response.getStatus());
        assertNotNull(response.getMessageId());

        verify(blockListService, times(1)).isBlocked("+1234567890");
        verify(smsVendorService, times(1)).sendSms("+1234567890", "Test message");
        verify(kafkaProducerService, times(1)).sendSmsEvent(any(SmsEvent.class));
    }

    @Test
    void testSendSms_Blocked() {
        SmsRequest request = new SmsRequest("+9999999999", "Test message", "user123");
        when(blockListService.isBlocked(anyString())).thenReturn(true);

        
        SmsResponse response = smsService.sendSms(request);

        assertFalse(response.isSuccess());
        assertEquals("Phone number is blocked", response.getMessage());
        assertEquals("BLOCKED", response.getStatus());
        assertNotNull(response.getMessageId());

        verify(blockListService, times(1)).isBlocked("+9999999999");
        verify(smsVendorService, never()).sendSms(anyString(), anyString());
        verify(kafkaProducerService, times(1)).sendSmsEvent(any(SmsEvent.class));
    }

    @Test
    void testSendSms_VendorFail() {
        SmsRequest request = new SmsRequest("+1234567890", "Test message", "user123");
        when(blockListService.isBlocked(anyString())).thenReturn(false);
        when(smsVendorService.sendSms(anyString(), anyString())).thenReturn("FAIL");

        SmsResponse response = smsService.sendSms(request);

        assertFalse(response.isSuccess());
        assertEquals("SMS sending failed", response.getMessage());
        assertEquals("FAIL", response.getStatus());
        assertNotNull(response.getMessageId());

        verify(kafkaProducerService, times(1)).sendSmsEvent(any(SmsEvent.class));
    }

    @Test
    void testSendSms_MissingPhoneNumber() {
        SmsRequest request = new SmsRequest(null, "Test message", "user123");

        SmsResponse response = smsService.sendSms(request);

        assertFalse(response.isSuccess());
        assertEquals("Phone number is required", response.getMessage());
        assertEquals("FAIL", response.getStatus());

        verify(blockListService, never()).isBlocked(anyString());
        verify(smsVendorService, never()).sendSms(anyString(), anyString());
    }

    @Test
    void testSendSms_MissingMessage() {
        SmsRequest request = new SmsRequest("+1234567890", "", "user123");

        SmsResponse response = smsService.sendSms(request);
        assertFalse(response.isSuccess());
        assertEquals("Message is required", response.getMessage());
        assertEquals("FAIL", response.getStatus());
    }

    @Test
    void testSendSms_MissingUserId() {
        SmsRequest request = new SmsRequest("+1234567890", "Test message", null);

        SmsResponse response = smsService.sendSms(request);

        assertFalse(response.isSuccess());
        assertEquals("User ID is required", response.getMessage());
        assertEquals("FAIL", response.getStatus());
    }
}
