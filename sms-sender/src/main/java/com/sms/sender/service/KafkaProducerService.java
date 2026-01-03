package com.sms.sender.service;

import com.sms.sender.model.SmsEvent;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.kafka.core.KafkaTemplate;
import org.springframework.kafka.support.SendResult;
import org.springframework.stereotype.Service;

import java.util.concurrent.CompletableFuture;

@Service
public class KafkaProducerService {

    private static final Logger logger = LoggerFactory.getLogger(KafkaProducerService.class);

    @Autowired
    private KafkaTemplate<String, SmsEvent> kafkaTemplate;

    @Value("${kafka.topic.sms-events}")
    private String smsTopic;

    /**
     * Sends an SMS event to Kafka topic
     * @param smsEvent The SMS event to send
     */
    public void sendSmsEvent(SmsEvent smsEvent) {
        try {
            logger.info("Sending SMS event to Kafka: messageId={}, status={}", 
                smsEvent.getMessageId(), smsEvent.getStatus());
            
            CompletableFuture<SendResult<String, SmsEvent>> future = 
                kafkaTemplate.send(smsTopic, smsEvent.getMessageId(), smsEvent);
            
            future.whenComplete((result, ex) -> {
                if (ex == null) {
                    logger.info("Successfully sent SMS event to Kafka: messageId={}, partition={}, offset={}", 
                        smsEvent.getMessageId(),
                        result.getRecordMetadata().partition(),
                        result.getRecordMetadata().offset());
                } else {
                    logger.error("Failed to send SMS event to Kafka: messageId={}, error={}", 
                        smsEvent.getMessageId(), ex.getMessage());
                }
            });
        } catch (Exception e) {
            logger.error("Error sending SMS event to Kafka: messageId={}, error={}", 
                smsEvent.getMessageId(), e.getMessage(), e);
        }
    }
}
