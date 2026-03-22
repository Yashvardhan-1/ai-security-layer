# Manual Testing Guide

This document provides comprehensive curl commands for testing all authentication and authorization scenarios in the AI Security Layer.

## Prerequisites

1. Start the server:
```bash
go run ./cmd/server
```

2. Generate JWT tokens for testing:
```bash
# Generate developer JWT token
DEV_JWT=$(go run ./cmd/jwt-gen -user=developer -roles=developer -attrs=department=engineering | tail -1)

# Generate admin JWT token  
ADMIN_JWT=$(go run ./cmd/jwt-gen -user=admin -roles=admin -attrs=department=platform | tail -1)

# Generate viewer JWT token
VIEWER_JWT=$(go run ./cmd/jwt-gen -user=viewer -roles=viewer -attrs=department=support | tail -1)

echo "Developer JWT: $DEV_JWT"
echo "Admin JWT: $ADMIN_JWT" 
echo "Viewer JWT: $VIEWER_JWT"
```

## Health Check (No Auth Required)

```bash
# Basic health check
curl -v http://localhost:8080/v1/health
```

## Authentication Tests

### 1. API Key Authentication

#### Valid API Keys (from configs/server.yaml)

```bash
# Developer API Key
curl -X POST http://localhost:8080/v1/tool/execute \
  -H "Content-Type: application/json" \
  -H "Authorization: dev-key-123" \
  -d '{
    "id": "test-001",
    "user_id": "developer", 
    "tool_name": "readFile",
    "input": {"path": "/etc/hosts"}
  }'

# Admin API Key
curl -X POST http://localhost:8080/v1/tool/execute \
  -H "Content-Type: application/json" \
  -H "Authorization: admin-key-456" \
  -d '{
    "id": "test-002",
    "user_id": "admin",
    "tool_name": "deleteUser", 
    "input": {"user_id": "testuser"}
  }'
```

#### Invalid API Keys

```bash
# Invalid API key
curl -X POST http://localhost:8080/v1/tool/execute \
  -H "Content-Type: application/json" \
  -H "Authorization: invalid-key-999" \
  -d '{
    "id": "test-003",
    "user_id": "developer",
    "tool_name": "readFile",
    "input": {"path": "/etc/hosts"}
  }'

# Missing API key
curl -X POST http://localhost:8080/v1/tool/execute \
  -H "Content-Type: application/json" \
  -d '{
    "id": "test-004", 
    "user_id": "developer",
    "tool_name": "readFile",
    "input": {"path": "/etc/hosts"}
  }'
```

### 2. JWT Authentication

#### Valid JWT Tokens

```bash
# Developer JWT (replace with actual token)
curl -X POST http://localhost:8080/v1/tool/execute \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $DEV_JWT" \
  -d '{
    "id": "test-005",
    "user_id": "developer",
    "tool_name": "readFile", 
    "input": {"path": "/etc/hosts"}
  }'

# Admin JWT
curl -X POST http://localhost:8080/v1/tool/execute \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $ADMIN_JWT" \
  -d '{
    "id": "test-006",
    "user_id": "admin",
    "tool_name": "deleteUser",
    "input": {"user_id": "testuser"}
  }'

# Viewer JWT
curl -X POST http://localhost:8080/v1/tool/execute \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $VIEWER_JWT" \
  -d '{
    "id": "test-007", 
    "user_id": "viewer",
    "tool_name": "readFile",
    "input": {"path": "/etc/hosts"}
  }'
```

#### Invalid JWT Tokens

```bash
# Invalid JWT signature
curl -X POST http://localhost:8080/v1/tool/execute \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIiwibmFtZSI6IkpvaG4gRG9lIiwiaWF0IjoxNTE2MjM5MDIyfQ.SflKxwRJSMeKKF2QT4fwpMeJf36POk6yJV_adQssw5c" \
  -d '{
    "id": "test-008",
    "user_id": "developer", 
    "tool_name": "readFile",
    "input": {"path": "/etc/hosts"}
  }'

# Malformed JWT
curl -X POST http://localhost:8080/v1/tool/execute \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer invalid.jwt.token" \
  -d '{
    "id": "test-009",
    "user_id": "developer",
    "tool_name": "readFile", 
    "input": {"path": "/etc/hosts"}
  }'
```

## Authorization Tests (RBAC)

### Tool Sensitivity Levels

Based on configs/server.yaml:
- `readFile`: sensitivity 2 (low) - allows viewer, developer, admin
- `writeFile`: sensitivity 5 (medium) - allows developer, admin  
- `deleteUser`: sensitivity 9 (high) - allows admin only

### 1. Low Sensitivity Tool (readFile - sensitivity 2)

```bash
# ✅ Viewer should be allowed
curl -X POST http://localhost:8080/v1/tool/execute \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $VIEWER_JWT" \
  -d '{
    "id": "test-101",
    "user_id": "viewer",
    "tool_name": "readFile",
    "input": {"path": "/etc/hosts"}
  }'

# ✅ Developer should be allowed  
curl -X POST http://localhost:8080/v1/tool/execute \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $DEV_JWT" \
  -d '{
    "id": "test-102", 
    "user_id": "developer",
    "tool_name": "readFile",
    "input": {"path": "/etc/hosts"}
  }'

# ✅ Admin should be allowed
curl -X POST http://localhost:8080/v1/tool/execute \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $ADMIN_JWT" \
  -d '{
    "id": "test-103",
    "user_id": "admin", 
    "tool_name": "readFile",
    "input": {"path": "/etc/hosts"}
  }'
```

### 2. Medium Sensitivity Tool (writeFile - sensitivity 5)

```bash
# ❌ Viewer should be denied
curl -X POST http://localhost:8080/v1/tool/execute \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $VIEWER_JWT" \
  -d '{
    "id": "test-201",
    "user_id": "viewer",
    "tool_name": "writeFile",
    "input": {"path": "/tmp/test.txt", "content": "Hello World"}
  }'

# ✅ Developer should be allowed
curl -X POST http://localhost:8080/v1/tool/execute \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $DEV_JWT" \
  -d '{
    "id": "test-202",
    "user_id": "developer", 
    "tool_name": "writeFile",
    "input": {"path": "/tmp/test.txt", "content": "Hello World"}
  }'

# ✅ Admin should be allowed
curl -X POST http://localhost:8080/v1/tool/execute \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $ADMIN_JWT" \
  -d '{
    "id": "test-203",
    "user_id": "admin",
    "tool_name": "writeFile", 
    "input": {"path": "/tmp/test.txt", "content": "Hello World"}
  }'
```

### 3. High Sensitivity Tool (deleteUser - sensitivity 9)

```bash
# ❌ Viewer should be denied
curl -X POST http://localhost:8080/v1/tool/execute \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $VIEWER_JWT" \
  -d '{
    "id": "test-301",
    "user_id": "viewer",
    "tool_name": "deleteUser",
    "input": {"user_id": "testuser"}
  }'

# ❌ Developer should be denied
curl -X POST http://localhost:8080/v1/tool/execute \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $DEV_JWT" \
  -d '{
    "id": "test-302",
    "user_id": "developer",
    "tool_name": "deleteUser",
    "input": {"user_id": "testuser"}
  }'

# ✅ Admin should be allowed
curl -X POST http://localhost:8080/v1/tool/execute \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $ADMIN_JWT" \
  -d '{
    "id": "test-303", 
    "user_id": "admin",
    "tool_name": "deleteUser",
    "input": {"user_id": "testuser"}
  }'
```

### 4. Unknown Tool (Default Deny)

```bash
# ❌ All users should be denied for unknown tools
curl -X POST http://localhost:8080/v1/tool/execute \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $ADMIN_JWT" \
  -d '{
    "id": "test-401",
    "user_id": "admin",
    "tool_name": "unknownTool", 
    "input": {"param": "value"}
  }'
```

## User ID Mismatch Tests

```bash
# ❌ Token user_id doesn't match call user_id
curl -X POST http://localhost:8080/v1/tool/execute \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $DEV_JWT" \
  -d '{
    "id": "test-501",
    "user_id": "admin",
    "tool_name": "readFile",
    "input": {"path": "/etc/hosts"}
  }'

# ❌ API key user_id doesn't match call user_id  
curl -X POST http://localhost:8080/v1/tool/execute \
  -H "Content-Type: application/json" \
  -H "Authorization: dev-key-123" \
  -d '{
    "id": "test-502",
    "user_id": "admin",
    "tool_name": "readFile", 
    "input": {"path": "/etc/hosts"}
  }'
```

## Edge Cases

### 1. Malformed Requests

```bash
# Missing required fields
curl -X POST http://localhost:8080/v1/tool/execute \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $DEV_JWT" \
  -d '{
    "id": "test-601"
  }'

# Invalid JSON
curl -X POST http://localhost:8080/v1/tool/execute \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $DEV_JWT" \
  -d '{"invalid": json}'

# Empty request body
curl -X POST http://localhost:8080/v1/tool/execute \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $DEV_JWT"
```

### 2. Different Authorization Header Formats

```bash
# Without "Bearer" prefix (should work with JWT)
curl -X POST http://localhost:8080/v1/tool/execute \
  -H "Content-Type: application/json" \
  -H "Authorization: $DEV_JWT" \
  -d '{
    "id": "test-701",
    "user_id": "developer",
    "tool_name": "readFile",
    "input": {"path": "/etc/hosts"}
  }'

# With "Bearer" prefix (should work with JWT)
curl -X POST http://localhost:8080/v1/tool/execute \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $DEV_JWT" \
  -d '{
    "id": "test-702", 
    "user_id": "developer",
    "tool_name": "readFile",
    "input": {"path": "/etc/hosts"}
  }'

# API key with "Bearer" prefix (should still work)
curl -X POST http://localhost:8080/v1/tool/execute \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer dev-key-123" \
  -d '{
    "id": "test-703",
    "user_id": "developer",
    "tool_name": "readFile",
    "input": {"path": "/etc/hosts"}
  }'
```

## Expected Response Formats

### Successful Response
```json
{
  "output": {
    "message": "Tool executed successfully (mock)",
    "tool": "readFile",
    "upstream": "http://localhost:8081/tools/readFile",
    "sensitivity": 2,
    "input": {"path": "/etc/hosts"}
  },
  "error": "",
  "blocked": false,
  "risk_score": 20
}
```

### Blocked Response (Authentication Failed)
```json
{
  "output": null,
  "error": "Authentication failed: invalid authentication token",
  "blocked": true,
  "risk_score": 0
}
```

### Blocked Response (Authorization Failed)
```json
{
  "output": null,
  "error": "Access denied: insufficient permissions", 
  "blocked": true,
  "risk_score": 0
}
```

### Blocked Response (User ID Mismatch)
```json
{
  "output": null,
  "error": "User ID mismatch",
  "blocked": true,
  "risk_score": 0
}
```

## Testing Checklist

### Authentication
- [ ] Valid API key authentication
- [ ] Valid JWT authentication  
- [ ] Invalid API key rejection
- [ ] Invalid JWT rejection
- [ ] Missing authentication rejection
- [ ] Malformed JWT rejection

### Authorization (RBAC)
- [ ] Viewer access to low sensitivity tools (readFile)
- [ ] Viewer denied access to medium sensitivity tools (writeFile)
- [ ] Viewer denied access to high sensitivity tools (deleteUser)
- [ ] Developer access to low and medium sensitivity tools
- [ ] Developer denied access to high sensitivity tools
- [ ] Admin access to all sensitivity levels
- [ ] Unknown tool rejection (default deny)

### Security
- [ ] User ID mismatch detection
- [ ] Proper error messages (no information leakage)
- [ ] Authorization header format flexibility

### Edge Cases
- [ ] Malformed JSON handling
- [ ] Missing required fields handling
- [ ] Empty request body handling
- [ ] Different authorization header formats

## Performance Testing

```bash
# Simple load test with curl (install apache2-utils for ab)
ab -n 1000 -c 10 -H "Authorization: Bearer $DEV_JWT" \
   -p test-payload.json -T application/json \
   http://localhost:8080/v1/tool/execute

# Create test payload file
echo '{
  "id": "load-test",
  "user_id": "developer", 
  "tool_name": "readFile",
  "input": {"path": "/etc/hosts"}
}' > test-payload.json
```

## Debugging Tips

1. **Check server logs**: The server outputs structured JSON logs showing authentication and authorization decisions.

2. **Verify JWT tokens**: Use https://jwt.io to decode and verify JWT token contents.

3. **Check configuration**: Ensure `configs/server.yaml` has the correct API keys and tool configurations.

4. **Network issues**: Use `-v` flag with curl to see detailed HTTP headers and responses.

5. **Test incrementally**: Start with health check, then authentication, then authorization to isolate issues.