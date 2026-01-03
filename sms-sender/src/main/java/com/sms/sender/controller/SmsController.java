package com.sms.sender.controller;

import com.sms.sender.model.SmsRequest;
import com.sms.sender.model.SmsResponse;
import com.sms.sender.service.SmsService;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.http.HttpStatus;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.*;

@RestController
@RequestMapping("/v1/sms")
public class SmsController {

    private static final Logger logger = LoggerFactory.getLogger(SmsController.class);

    @Autowired
    private SmsService smsService;

    /**

     * @param request 
     * @return
     */
    @PostMapping("/send")
    public ResponseEntity<SmsResponse> sendSms(@RequestBody SmsRequest request) {
        logger.info("Received SMS send request for phone: {}, userId: {}", 
            request.getPhoneNumber(), request.getUserId());
        try {
            SmsResponse response = smsService.sendSms(request);
            HttpStatus status = response.isSuccess() ? HttpStatus.OK : HttpStatus.BAD_REQUEST;
            
            return ResponseEntity.status(status).body(response);
        } catch (Exception e) {
            logger.error("Error processing SMS request: {}", e.getMessage(), e);
            SmsResponse errorResponse = new SmsResponse(
                false, 
                "Internal server error: " + e.getMessage(), 
                null, 
                "ERROR"
            );
            return ResponseEntity.status(HttpStatus.INTERNAL_SERVER_ERROR).body(errorResponse);
        }
    }

    @GetMapping("/health")
    public ResponseEntity<String> health() {
        return ResponseEntity.ok("SMS Sender Service is healthy");
    }
}
