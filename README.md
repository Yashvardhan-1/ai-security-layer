# AI Security Layer

A production-grade middleware security layer (AI Firewall) for agentic systems that intercepts every tool call, audits inputs/outputs, enforces policies, and maintains immutable audit logs.

## Architecture

```
User → LLM → Tool Router → 🔐 Security Layer → Tool Executor
                                  ↓
                          Audit Log / SIEM
```

## Features

- **Tool Call Interception**: Every tool call passes through security middleware
- **Policy Enforcement**: RBAC/ABAC with YAML-based policies
- **Input Validation**: JSON schema validation + injection detection
- **Risk Scoring**: Composite risk assessment with configurable thresholds
- **Output Sanitization**: Redacts secrets, PII, and sensitive data
- **Immutable Audit Trail**: Append-only logging with hash chain integrity
- **Rate Limiting**: Per-user, per-tool rate limiting
- **Hot Reload**: Policy updates without server restart

## Quick Start

### Prerequisites

- Go 1.21 or later
- SQLite (for audit storage)

### Installation

```bash
# Clone the repository
git clone <repository-url>
cd ai-security-layer

# Download dependencies
make deps

# Build the binary
make build

# Run the server
make run
```

### Testing the API

```bash
# Health check
curl http://localhost:8080/v1/health

# Execute a tool with API key authentication
curl -X POST http://localhost:8080/v1/tool/execute \
  -H "Content-Type: application/json" \
  -H "Authorization: dev-key-123" \
  -d '{
    "id": "test-001",
    "user_id": "developer",
    "tool_name": "readFile",
    "input": {"path": "/etc/hosts"}
  }'

# Generate JWT token for testing
make jwt  # Creates token for developer user
make jwt-admin  # Creates token for admin user

# Execute a tool with JWT authentication
JWT_TOKEN=$(make jwt | tail -1)
curl -X POST http://localhost:8080/v1/tool/execute \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $JWT_TOKEN" \
  -d '{
    "id": "test-002",
    "user_id": "developer",
    "tool_name": "writeFile",
    "input": {"path": "/tmp/test.txt", "content": "Hello World"}
  }'
```

## Configuration

- **Server Config**: `configs/server.yaml`
- **Security Policies**: `policies/default.yaml`

## Development

```bash
# Run tests
make test

# Run with coverage
make test-coverage

# Format code
make fmt

# Development server with auto-reload
make dev
```

## Security Model

### Default Deny
All tool calls are denied by default unless explicitly allowed by policy.

### Middleware Chain
1. **Auth**: JWT/API key validation
2. **Validation**: Schema + injection detection  
3. **Policy**: RBAC/ABAC evaluation
4. **Risk Scoring**: Composite risk assessment
5. **Tool Execution**: Proxy to upstream services
6. **Sanitization**: Output redaction
7. **Audit**: Immutable logging

### Risk Scoring Factors
- Tool sensitivity (30%)
- User trust level (25%)
- Input entropy/length (15%)
- Rate anomaly (15%)
- Parameter flags (15%)

## Authentication

The security layer supports two authentication methods:

### API Keys
Configure in `configs/server.yaml`:
```yaml
security:
  api_keys:
    - key: "dev-key-123"
      user_id: "developer"
      roles: ["developer"]
      attributes:
        department: "engineering"
```

### JWT Tokens
Generate test tokens:
```bash
# Developer token
make jwt

# Admin token  
make jwt-admin

# Custom token
go run ./cmd/jwt-gen -user=myuser -roles=admin,developer -attrs=dept=security
```

## TODO

Implementation status:

- [x] Project scaffolding
- [x] Auth middleware (JWT + API key validation)
- [x] Basic RBAC enforcement
- [ ] Policy engine (YAML-based RBAC/ABAC)
- [ ] Input validation (schema + injection detection)
- [ ] Risk scoring model
- [ ] Output sanitization
- [ ] Audit logging with SQLite
- [ ] Integration tests
- [ ] Docker deployment

## License

MIT License