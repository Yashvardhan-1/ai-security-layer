#!/bin/bash

# AI Security Layer - Authentication & Authorization Test Script
# This script runs through key test scenarios automatically

set -e

BASE_URL="http://localhost:8080"
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${YELLOW}🔐 AI Security Layer - Authentication & Authorization Tests${NC}"
echo "=================================================="

# Check if server is running
echo -e "\n${YELLOW}1. Checking server health...${NC}"
if curl -s "$BASE_URL/v1/health" > /dev/null; then
    echo -e "${GREEN}✅ Server is running${NC}"
else
    echo -e "${RED}❌ Server is not running. Please start with: go run ./cmd/server${NC}"
    exit 1
fi

# Generate JWT tokens
echo -e "\n${YELLOW}2. Generating JWT tokens...${NC}"
DEV_JWT=$(go run ./cmd/jwt-gen -user=developer -roles=developer -attrs=department=engineering 2>/dev/null | tail -1)
ADMIN_JWT=$(go run ./cmd/jwt-gen -user=admin -roles=admin -attrs=department=platform 2>/dev/null | tail -1)
VIEWER_JWT=$(go run ./cmd/jwt-gen -user=viewer -roles=viewer -attrs=department=support 2>/dev/null | tail -1)

echo -e "${GREEN}✅ JWT tokens generated${NC}"

# Test function
test_request() {
    local test_name="$1"
    local expected_result="$2" # "success" or "blocked"
    local auth_header="$3"
    local payload="$4"
    
    echo -e "\n${YELLOW}Testing: $test_name${NC}"
    
    response=$(curl -s -X POST "$BASE_URL/v1/tool/execute" \
        -H "Content-Type: application/json" \
        -H "Authorization: $auth_header" \
        -d "$payload")
    
    blocked=$(echo "$response" | grep -o '"blocked":[^,]*' | cut -d: -f2)
    
    if [ "$expected_result" = "success" ]; then
        if [ "$blocked" = "false" ]; then
            echo -e "${GREEN}✅ PASS - Request allowed as expected${NC}"
        else
            echo -e "${RED}❌ FAIL - Request was blocked but should have been allowed${NC}"
            echo "Response: $response"
        fi
    else
        if [ "$blocked" = "true" ]; then
            echo -e "${GREEN}✅ PASS - Request blocked as expected${NC}"
        else
            echo -e "${RED}❌ FAIL - Request was allowed but should have been blocked${NC}"
            echo "Response: $response"
        fi
    fi
}

echo -e "\n${YELLOW}3. Authentication Tests${NC}"
echo "========================"

# Valid API key
test_request "Valid API Key (Developer)" "success" "dev-key-123" '{
    "id": "test-001",
    "user_id": "developer",
    "tool_name": "readFile",
    "input": {"path": "/etc/hosts"}
}'

# Invalid API key
test_request "Invalid API Key" "blocked" "invalid-key-999" '{
    "id": "test-002", 
    "user_id": "developer",
    "tool_name": "readFile",
    "input": {"path": "/etc/hosts"}
}'

# Valid JWT
test_request "Valid JWT (Developer)" "success" "Bearer $DEV_JWT" '{
    "id": "test-003",
    "user_id": "developer",
    "tool_name": "readFile",
    "input": {"path": "/etc/hosts"}
}'

# Invalid JWT
test_request "Invalid JWT" "blocked" "Bearer invalid.jwt.token" '{
    "id": "test-004",
    "user_id": "developer", 
    "tool_name": "readFile",
    "input": {"path": "/etc/hosts"}
}'

echo -e "\n${YELLOW}4. Authorization Tests (RBAC)${NC}"
echo "============================="

# Low sensitivity tool - all roles should work
test_request "Viewer → readFile (low sensitivity)" "success" "Bearer $VIEWER_JWT" '{
    "id": "test-101",
    "user_id": "viewer",
    "tool_name": "readFile", 
    "input": {"path": "/etc/hosts"}
}'

test_request "Developer → readFile (low sensitivity)" "success" "Bearer $DEV_JWT" '{
    "id": "test-102",
    "user_id": "developer",
    "tool_name": "readFile",
    "input": {"path": "/etc/hosts"}
}'

test_request "Admin → readFile (low sensitivity)" "success" "Bearer $ADMIN_JWT" '{
    "id": "test-103",
    "user_id": "admin",
    "tool_name": "readFile",
    "input": {"path": "/etc/hosts"}
}'

# Medium sensitivity tool - viewer should be blocked
test_request "Viewer → writeFile (medium sensitivity)" "blocked" "Bearer $VIEWER_JWT" '{
    "id": "test-201",
    "user_id": "viewer",
    "tool_name": "writeFile",
    "input": {"path": "/tmp/test.txt", "content": "Hello"}
}'

test_request "Developer → writeFile (medium sensitivity)" "success" "Bearer $DEV_JWT" '{
    "id": "test-202", 
    "user_id": "developer",
    "tool_name": "writeFile",
    "input": {"path": "/tmp/test.txt", "content": "Hello"}
}'

# High sensitivity tool - only admin should work
test_request "Viewer → deleteUser (high sensitivity)" "blocked" "Bearer $VIEWER_JWT" '{
    "id": "test-301",
    "user_id": "viewer",
    "tool_name": "deleteUser",
    "input": {"user_id": "testuser"}
}'

test_request "Developer → deleteUser (high sensitivity)" "blocked" "Bearer $DEV_JWT" '{
    "id": "test-302",
    "user_id": "developer", 
    "tool_name": "deleteUser",
    "input": {"user_id": "testuser"}
}'

test_request "Admin → deleteUser (high sensitivity)" "success" "Bearer $ADMIN_JWT" '{
    "id": "test-303",
    "user_id": "admin",
    "tool_name": "deleteUser",
    "input": {"user_id": "testuser"}
}'

echo -e "\n${YELLOW}5. Security Tests${NC}"
echo "=================="

# User ID mismatch
test_request "User ID Mismatch (JWT)" "blocked" "Bearer $DEV_JWT" '{
    "id": "test-501",
    "user_id": "admin",
    "tool_name": "readFile",
    "input": {"path": "/etc/hosts"}
}'

# Unknown tool (default deny)
test_request "Unknown Tool (Default Deny)" "blocked" "Bearer $ADMIN_JWT" '{
    "id": "test-401",
    "user_id": "admin",
    "tool_name": "unknownTool",
    "input": {"param": "value"}
}'

echo -e "\n${YELLOW}6. Test Summary${NC}"
echo "==============="
echo -e "${GREEN}🎉 All tests completed!${NC}"
echo ""
echo "For more comprehensive testing, see TESTING.md"
echo "For manual testing with different scenarios, use the curl commands in TESTING.md"