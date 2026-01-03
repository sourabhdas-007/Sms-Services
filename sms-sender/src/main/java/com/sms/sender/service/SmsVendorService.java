package com.sms.sender.service;

import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.stereotype.Service;

import java.util.Random;

@Service
public class SmsVendorService {

    private static final Logger logger = LoggerFactory.getLogger(SmsVendorService.class);
    private final Random random = new Random();
    public String sendSms(String phoneNumber, String message) {
        logger.info("Sending SMS to {} via 3rd party vendor (mock)", phoneNumber);
        try {
            Thread.sleep(100);
            boolean success = random.nextInt(100) < 90;
            String status = success ? "SUCCESS" : "FAIL";
            if (success) {
                logger.info("SMS sent successfully to {}", phoneNumber);
            } else {
                logger.warn("SMS sending failed for {}", phoneNumber);
            }
            return status;
        } catch (InterruptedException e) {
            logger.error("SMS sending interrupted for {}", phoneNumber, e);
            Thread.currentThread().interrupt();
            return "FAIL";
        }
    }
}
