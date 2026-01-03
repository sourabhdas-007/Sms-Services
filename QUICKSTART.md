# Quick Start Guide

This guide will help you get the Polyglot Distributed SMS Service up and running quickly.

## Prerequisites Check

Before starting, ensure you have:
- Java 17 or higher
- Go 1.21 or higher
- Maven 3.6 or higher
- Docker and Docker Compose

Verify Docker:
```bash
docker --version
docker-compose --version
```

## Step-by-Step Setup

### Step 1: Build SMS Sender (Java → JAR)

```bash
# Build SMS Sender (Java → JAR)
cd sms-sender
mvn clean package -DskipTests

# Expected output:
BUILD SUCCESS
target/app.jar
```


### Step 2: Start All Services
From the project root directory:
  Open a new terminal:

  ```bash
   docker-compose up --build
   docker ps
  ```
You should see 6 containers running:
SMS Sender → http://localhost:8080
SMS Store → http://localhost:8081
Kafka
Zookeeper
Redis
MongoDB
  


### Step 3: Verify Services are Running

```bash
# Check SMS Sender (Java)
curl http://localhost:8080/v1/sms/health

# Check SMS Store (GoLang)
curl http://localhost:8081/health
```

## Testing the System

### Manual Test - Send an SMS

```bash
curl -X POST http://localhost:8080/v1/sms/send \
  -H "Content-Type: application/json" \
  -d '{
    "phoneNumber": "+1234567890",
    "message": "Hello World!",
    "userId": "user123"
  }'
```

Expected response:
```json
{
  "success": true,
  "message": "SMS sent successfully",
  "messageId": "uuid-here",
  "status": "SUCCESS"
}
```

### Check Message History

Wait 2 seconds for Kafka to process, then:

```bash
curl http://localhost:8081/v1/user/user123/messages
```

Expected response:
```json
{
  "userId": "user123",
  "messages": [
    {
      "messageId": "uuid-here",
      "phoneNumber": "+1234567890",
      "message": "Hello World!",
      "userId": "user123",
      "status": "SUCCESS",
      "timestamp": "2024-01-01T10:00:00Z"
    }
  ],
  "totalCount": 1
}
```

### Automated Test Suite

Run the comprehensive test script:

```bash
./test-system.sh
```

This will test:
1. ✅ Send SMS to valid number
2. ✅ Retrieve message history
3. ✅ Block phone number functionality
4. ✅ Send SMS to blocked number
5. ✅ Send multiple messages

## Testing Block List Feature

### Add a number to block list:
```bash
docker exec redis redis-cli SET "blocked:+9999999999" "true"
```

### Try to send SMS to blocked number:
```bash
curl -X POST http://localhost:8080/v1/sms/send \
  -H "Content-Type: application/json" \
  -d '{
    "phoneNumber": "+9999999999",
    "message": "This should be blocked",
    "userId": "user456"
  }'
```

Expected response:
```json
{
  "success": false,
  "message": "Phone number is blocked",
  "messageId": "uuid-here",
  "status": "BLOCKED"
}
```

### Remove from block list:
```bash
docker exec redis redis-cli DEL "blocked:+9999999999"
```

## Viewing Data

### MongoDB (Message History)
```bash
docker exec -it mongodb mongosh sms_store
db.sms_messages.find().pretty()
```

### Redis (Block List)
```bash
docker exec -it redis redis-cli
KEYS blocked:*
GET blocked:+9999999999
```

### Kafka Topics
```bash
docker exec -it kafka kafka-topics --list --bootstrap-server localhost:9092
docker exec -it kafka kafka-console-consumer --bootstrap-server localhost:9092 --topic sms-events --from-beginning
```

## Running Tests

### Java Tests
```bash
cd sms-sender
mvn test
```

### GoLang Tests
```bash
cd sms-store
go test ./...
```

## Stopping Services

### Stop Applications
- Press `Ctrl+C` in terminal running the services

### Stop Infrastructure
```bash
docker-compose down
```

### Stop Infrastructure and Remove Data
```bash
docker-compose down -v
```

## Troubleshooting

### Port Already in Use
If you see "port already in use" errors:
```bash
# Check what's using the port
lsof -i :8080  # or :8081, :9092, :27017, :6379

# Kill the process if needed
kill -9 <PID>
```

### Kafka Connection Issues
```bash
# Check Kafka logs
docker logs kafka

# Restart Kafka
docker-compose restart kafka
```

### MongoDB Connection Issues
```bash
# Check MongoDB logs
docker logs mongodb

# Restart MongoDB
docker-compose restart mongodb
```



## Architecture Overview

```
┌─────────────┐
│   Client    │
└──────┬──────┘
       │
       │ HTTP POST /v1/sms/send
       │
       ▼
┌─────────────────────────────────┐
│   SMS Sender (Java)             │
│   - Validates request           │
│   - Checks Redis block list     │
│   - Calls mock SMS vendor       │
│   - Publishes to Kafka          │
└──────────┬──────────────────────┘
           │
           │ Kafka Event
           │
           ▼
     ┌──────────┐
     │  Kafka   │
     └────┬─────┘
          │
          │ Consumes Event
          │
          ▼
┌─────────────────────────────────┐
│   SMS Store (GoLang)            │
│   - Consumes Kafka events       │
│   - Stores in MongoDB           │
│   - Provides history API        │
└─────────────────────────────────┘
           │
           │ HTTP GET /v1/user/{id}/messages
           │
           ▼
     ┌──────────┐
     │  Client  │
     └──────────┘
```

