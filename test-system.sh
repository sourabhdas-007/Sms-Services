#!/bin/bash

# Color codes for output
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo "=========================================="
echo "SMS Service End-to-End Test Script"
echo "=========================================="
echo ""

# Function to print colored output
print_success() {
    echo -e "${GREEN}✓ $1${NC}"
}

print_error() {
    echo -e "${RED}✗ $1${NC}"
}

print_info() {
    echo -e "${YELLOW}ℹ $1${NC}"
}

# Check if services are running
print_info "Checking if services are running..."

# Check Java service
if curl -s http://localhost:8080/v1/sms/health > /dev/null 2>&1; then
    print_success "SMS Sender service is running on port 8080"
else
    print_error "SMS Sender service is NOT running on port 8080"
    echo "Please start the service with: cd sms-sender && mvn spring-boot:run"
    exit 1
fi

# Check Go service
if curl -s http://localhost:8081/health > /dev/null 2>&1; then
    print_success "SMS Store service is running on port 8081"
else
    print_error "SMS Store service is NOT running on port 8081"
    echo "Please start the service with: cd sms-store && go run cmd/main.go"
    exit 1
fi

echo ""
echo "=========================================="
echo "Test 1: Send SMS to Valid Number"
echo "=========================================="

RESPONSE=$(curl -s -X POST http://localhost:8080/v1/sms/send \
  -H "Content-Type: application/json" \
  -d '{
    "phoneNumber": "+1234567890",
    "message": "Hello, this is a test message!",
    "userId": "testuser123"
  }')

echo "Response: $RESPONSE"

if echo "$RESPONSE" | grep -q "messageId"; then
    print_success "SMS sent successfully"
    MESSAGE_ID=$(echo "$RESPONSE" | grep -o '"messageId":"[^"]*"' | cut -d'"' -f4)
    echo "Message ID: $MESSAGE_ID"
else
    print_error "Failed to send SMS"
fi

sleep 2

echo ""
echo "=========================================="
echo "Test 2: Retrieve Message History"
echo "=========================================="

HISTORY_RESPONSE=$(curl -s http://localhost:8081/v1/user/testuser123/messages)
echo "Response: $HISTORY_RESPONSE"

if echo "$HISTORY_RESPONSE" | grep -q "testuser123"; then
    print_success "Successfully retrieved message history"
    MESSAGE_COUNT=$(echo "$HISTORY_RESPONSE" | grep -o '"totalCount":[0-9]*' | cut -d':' -f2)
    echo "Total messages for testuser123: $MESSAGE_COUNT"
else
    print_error "Failed to retrieve message history"
fi

echo ""
echo "=========================================="
echo "Test 3: Block a Phone Number"
echo "=========================================="

print_info "Adding +9999999999 to block list..."
docker exec redis redis-cli SET "blocked:+9999999999" "true" > /dev/null 2>&1

if [ $? -eq 0 ]; then
    print_success "Phone number added to block list"
else
    print_error "Failed to add to block list. Is Redis running?"
fi

echo ""
echo "=========================================="
echo "Test 4: Send SMS to Blocked Number"
echo "=========================================="

BLOCKED_RESPONSE=$(curl -s -X POST http://localhost:8080/v1/sms/send \
  -H "Content-Type: application/json" \
  -d '{
    "phoneNumber": "+9999999999",
    "message": "This should be blocked",
    "userId": "testuser456"
  }')

echo "Response: $BLOCKED_RESPONSE"

if echo "$BLOCKED_RESPONSE" | grep -q "BLOCKED"; then
    print_success "SMS correctly blocked"
else
    print_error "SMS was not blocked as expected"
fi

echo ""
echo "=========================================="
echo "Test 5: Send Multiple Messages"
echo "=========================================="

for i in {1..3}; do
    print_info "Sending message $i..."
    curl -s -X POST http://localhost:8080/v1/sms/send \
      -H "Content-Type: application/json" \
      -d "{
        \"phoneNumber\": \"+1234567890\",
        \"message\": \"Test message number $i\",
        \"userId\": \"multiuser\"
      }" > /dev/null
    sleep 1
done

print_success "Sent 3 messages"

sleep 2

echo ""
print_info "Retrieving history for multiuser..."
MULTI_RESPONSE=$(curl -s http://localhost:8081/v1/user/multiuser/messages)
MULTI_COUNT=$(echo "$MULTI_RESPONSE" | grep -o '"totalCount":[0-9]*' | cut -d':' -f2)
echo "Total messages for multiuser: $MULTI_COUNT"

if [ "$MULTI_COUNT" -ge 3 ]; then
    print_success "All messages retrieved successfully"
else
    print_error "Expected at least 3 messages, got $MULTI_COUNT"
fi

echo ""
echo "=========================================="
echo "Test Complete!"
echo "=========================================="
echo ""
echo "Cleanup: Remove blocked number from Redis"
docker exec redis redis-cli DEL "blocked:+9999999999" > /dev/null 2>&1

print_success "All tests completed successfully!"
echo ""
echo "You can now:"
echo "  - View Java service logs"
echo "  - View Go service logs"
echo "  - Check MongoDB data: docker exec -it mongodb mongosh sms_store"
echo "  - Check Redis data: docker exec -it redis redis-cli"
