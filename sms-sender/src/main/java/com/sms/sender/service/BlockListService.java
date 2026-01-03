package com.sms.sender.service;

import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.stereotype.Service;
import redis.clients.jedis.Jedis;
import redis.clients.jedis.JedisPool;

@Service
public class BlockListService {

    private static final Logger logger = LoggerFactory.getLogger(BlockListService.class);
    private static final String BLOCKED_KEY_PREFIX = "blocked:";

    @Autowired
    private JedisPool jedisPool;

    /**
     * Checks if a phone number is in the block list
     * @param phoneNumber The phone number to check
     * @return true if blocked, false otherwise
     */
    public boolean isBlocked(String phoneNumber) {
        try (Jedis jedis = jedisPool.getResource()) {
            String key = BLOCKED_KEY_PREFIX + phoneNumber;
            String value = jedis.get(key);
            boolean isBlocked = "true".equalsIgnoreCase(value);
            
            if (isBlocked) {
                logger.warn("Phone number {} is blocked", phoneNumber);
            }
            
            return isBlocked;
        } catch (Exception e) {
            logger.error("Error checking block list for phone number {}: {}", phoneNumber, e.getMessage());
            // Fail open - if Redis is down, don't block the SMS
            return false;
        }
    }

    /**
     * Adds a phone number to the block list
     * @param phoneNumber The phone number to block
     */
    public void blockPhoneNumber(String phoneNumber) {
        try (Jedis jedis = jedisPool.getResource()) {
            String key = BLOCKED_KEY_PREFIX + phoneNumber;
            jedis.set(key, "true");
            logger.info("Phone number {} added to block list", phoneNumber);
        } catch (Exception e) {
            logger.error("Error blocking phone number {}: {}", phoneNumber, e.getMessage());
            throw new RuntimeException("Failed to block phone number", e);
        }
    }

    /**
     * Removes a phone number from the block list
     * @param phoneNumber The phone number to unblock
     */
    public void unblockPhoneNumber(String phoneNumber) {
        try (Jedis jedis = jedisPool.getResource()) {
            String key = BLOCKED_KEY_PREFIX + phoneNumber;
            jedis.del(key);
            logger.info("Phone number {} removed from block list", phoneNumber);
        } catch (Exception e) {
            logger.error("Error unblocking phone number {}: {}", phoneNumber, e.getMessage());
            throw new RuntimeException("Failed to unblock phone number", e);
        }
    }
}
