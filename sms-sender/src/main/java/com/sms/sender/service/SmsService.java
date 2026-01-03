package com.sms.sender.service;

import com.sms.sender.model.SmsEvent;
import com.sms.sender.model.SmsRequest;
import com.sms.sender.model.SmsResponse;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.stereotype.Service;

import java.util.UUID;

@Service
public class SmsService {

    private static final Logger logger = LoggerFactory.getLogger(SmsService.class);

    private final BlockListService blockListService;
    private final SmsVendorService smsVendorService;
    private final KafkaProducerService kafkaProducerService;

    public SmsService(
            BlockListService blockListService,
            SmsVendorService smsVendorService,
            KafkaProducerService kafkaProducerService
    ) {
        this.blockListService = blockListService;
        this.smsVendorService = smsVendorService;
        this.kafkaProducerService = kafkaProducerService;
    }

    public SmsResponse sendSms(SmsRequest request) {
        String messageId = UUID.randomUUID().toString();
        String phoneNumber = normalizePhoneNumber(request.getPhoneNumber());
        logger.info(
                "Processing SMS: messageId={}, phoneNumber={}, userId={}",
                messageId, phoneNumber, request.getUserId()
        );
        if (phoneNumber == null || phoneNumber.isEmpty()) {
            return new SmsResponse(false, "Phone number is required", messageId, "FAIL");
        }

        if (request.getMessage() == null || request.getMessage().trim().isEmpty()) {
            return new SmsResponse(false, "Message is required", messageId, "FAIL");
        }

        if (request.getUserId() == null || request.getUserId().trim().isEmpty()) {
            return new SmsResponse(false, "User ID is required", messageId, "FAIL");
        }

        if (blockListService.isBlocked(phoneNumber)) {
            logger.warn("SMS blocked for phone number: {}", phoneNumber);

            SmsEvent blockedEvent = new SmsEvent(
                    messageId,
                    phoneNumber,
                    request.getMessage(),
                    request.getUserId(),
                    "BLOCKED"
            );
            kafkaProducerService.sendSmsEvent(blockedEvent);

            return new SmsResponse(false, "Phone number is blocked", messageId, "BLOCKED");
        }

        String vendorStatus = smsVendorService.sendSms(phoneNumber, request.getMessage());

        SmsEvent smsEvent = new SmsEvent(
                messageId,
                phoneNumber,
                request.getMessage(),
                request.getUserId(),
                vendorStatus
        );
        kafkaProducerService.sendSmsEvent(smsEvent);

        boolean success = "SUCCESS".equals(vendorStatus);
        String responseMessage = success ? "SMS sent successfully" : "SMS sending failed";

        logger.info("SMS completed: messageId={}, status={}", messageId, vendorStatus);

        return new SmsResponse(success, responseMessage, messageId, vendorStatus);
    }


    private String normalizePhoneNumber(String phoneNumber) {
        if (phoneNumber == null) return null;

        phoneNumber = phoneNumber.trim();

        if (!phoneNumber.startsWith("+")) {
            phoneNumber = "+" + phoneNumber;
        }

        return phoneNumber;
    }
}
