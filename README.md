# Polyglot Distributed SMS Service

A microservices-based SMS notification system consisting of two services:
- **SMS Sender Service (Java/Spring Boot)** - Gateway service that handles SMS sending requests
- **SMS Store Service (GoLang)** - Persistence service that stores and retrieves SMS history

## Architecture

```
Client → SMS Sender (Java) → Kafka → SMS Store (GoLang) → MongoDB
                ↓
              Redis (Block List)
```

## Prerequisites

- Java 17+
- Go 1.21+
- Docker & Docker Compose
- Maven 3.6+

## Quick Start

### 1. Build SMS Sender (Java → JAR)

```bash
  cd sms-sender
  mvn clean package -DskipTests
```

### Step 2: Start All Services
From the project root directory:

```bash
docker-compose up --build
```
This will Start:
- MongoDB (port 27017)
- Redis (port 6379)
- Kafka & Zookeeper (port 9092)
- Golang Service runs on `http://localhost:8081`
- Java Service runs on `http://localhost:8080`

## API Documentation

### SMS Sender Service

#### Send SMS
```bash
POST http://localhost:8080/v1/sms/send
Content-Type: application/json

{
  "phoneNumber": "+1234567890",
  "message": "Hello, this is a test message",
  "userId": "user123"
}
```

**Response:**
```json
{
  "success": true,
  "message": "SMS sent successfully",
  "messageId": "msg-uuid",
  "status": "SUCCESS"
}
```

### SMS Store Service

#### Get User Message History
```bash
GET http://localhost:8081/v1/user/{userId}/messages
```

**Response:**
```json
{
  "userId": "user123",
  "messages": [
    {
      "messageId": "msg-uuid",
      "phoneNumber": "+1234567890",
      "message": "Hello, this is a test message",
      "status": "SUCCESS",
      "timestamp": "2024-01-01T10:00:00Z"
    }
  ],
  "totalCount": 1
}
```

## Testing the System

### End-to-End Flow

1. **Send an SMS:**
```bash
curl -X POST http://localhost:8080/v1/sms/send \
  -H "Content-Type: application/json" \
  -d '{
    "phoneNumber": "+1234567890",
    "message": "Test message",
    "userId": "user123"
  }'
```

2. **Retrieve Message History:**
```bash
curl http://localhost:8081/v1/user/user123/messages
```

3. **Test Blocked User:**
```bash
# Add user to block list
docker exec -it redis redis-cli SET "blocked:+9156268109" "true"

# Try to send SMS to blocked number
curl -X POST http://localhost:8080/v1/sms/send \
  -H "Content-Type: application/json" \
  -d '{
    "phoneNumber": "+9156268109",
    "message": "This should be blocked",
    "userId": "user456"
  }'
```

## Project Structure

```
.
├── docker-compose.yml
├── README.md
├── sms-sender/              # Java Spring Boot Service
|   ├──Dockerfile
│   ├── pom.xml
│   └── src/
│       ├── main/
│       │   ├── java/
│       │   └── resources/
│       └── test/
└── sms-store/               # GoLang Service
    ├── go.mod
    ├── go.sum
    ├── Dockerfile
    ├── cmd/
    │   └── main.go
    ├── internal/
    │   ├── handler/
    │   ├── service/
    │   ├── repository/
    │   └── model/
    └── pkg/
```

## Configuration

### SMS Sender (application.properties)
- Server Port: 8080
- Kafka Bootstrap: localhost:9092
- Redis Host: localhost:6379

### SMS Store (config)
- Server Port: 8081
- MongoDB URI: mongodb://localhost:27017
- Kafka Bootstrap: localhost:9092

## Development

### Running Tests

**Java Service:**
```bash
cd sms-sender
mvn test
```

**GoLang Service:**
```bash
cd sms-store
go test ./...
```

## Troubleshooting

### Kafka Connection Issues
- Ensure Kafka is running: `docker ps`
- Check Kafka logs: `docker logs kafka`

### MongoDB Connection Issues
- Verify MongoDB is accessible: `docker exec -it mongodb mongosh`

### Redis Connection Issues
- Test Redis: `docker exec -it redis redis-cli ping`

## Technology Stack

- **Java Service:** Spring Boot 3.2, Spring Kafka, Jedis (Redis), RestTemplate
- **GoLang Service:** net/http, MongoDB Driver, Kafka Consumer
- **Infrastructure:** Kafka, MongoDB, Redis, Docker

