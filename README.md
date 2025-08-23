# DPoP (Demonstration of Proof-of-Possession) Authentication POC

## Table of Contents

- [Overview](#overview)
- [Project Structure](#project-structure)
- [How It Works](#how-it-works)
- [Security Analysis](#security-analysis)
- [Implementation Details](#implementation-details)
- [Security Improvements](#security-improvements)
- [Setup Instructions](#setup-instructions)

## Overview

This project demonstrates a complete implementation of DPoP (Demonstration of Proof-of-Possession) authentication system following RFC 9449. The implementation includes both frontend (React + TypeScript) and backend (Go + Fiber) components.

### Key Features

- RSA-2048 key pair generation and secure storage
- DPoP proof creation and validation
- Token binding with JWK thumbprints
- Replay attack protection (partial)
- IndexedDB for private key storage

## Project Structure

├── fe/ # Frontend (React + TypeScript)
│ ├── src/
│ │ ├── utils/dpop.tsx # DPoP implementation
│ │ ├── pages/homepage.tsx
│ │ └── types/dpop.ts
├── be/ # Backend (Go + Fiber)
│ ├── internal/authservice/
│ │ ├── dpop/ # DPoP validation logic
│ │ ├── middleware/ # DPoP middleware
│ │ ├── service/ # Authentication service
│ │ └── handler/ # HTTP handlers

## How It Works

### 1. Frontend - Key Generation & Storage

**Step 1: RSA Key Pair Generation**

```typescript
// fe/src/utils/dpop.tsx
async generateKeyPair(): Promise<DPoPKeyPair> {
  // Generate RSA-2048 key pair
  const keyPair = await window.crypto.subtle.generateKey({
    name: "RSASSA-PKCS1-v1_5",
    modulusLength: 2048,
    publicExponent: new Uint8Array([1, 0, 1]),
    hash: "SHA-256",
  }, true, ["sign", "verify"]);

  // Export public key as JWK and remove private key material
  // Store securely in IndexedDB
}
```

**Step 2: IndexedDB Storage**

```typescript
// Store key pair securely in IndexedDB
await this.keyStore.storeKeyPair(dpopKeyPair);
```

### 2. Authentication Flow

**Step 3: User Registration/Login**

```typescript
// Frontend sends request with DPoP proof
const response = await createDPoPRequest(
  "http://localhost:8080/api/v1/auth/login",
  {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(loginForm),
  }
);
```

**Step 4: DPoP Proof Creation**

```typescript
async createDPoPProof(httpMethod: string, httpUri: string, accessToken?: string): Promise<DPoPProof> {
  const claims = {
    jti: crypto.randomUUID(),           // Unique ID
    htm: httpMethod.toUpperCase(),      // HTTP Method
    htu: httpUri,                       // HTTP URI
    iat: Math.floor(Date.now() / 1000),
    ath: accessToken ? sha256(accessToken) : undefined // Access token hash
  };

  // Create JWT with header:
  // {
  //   "alg": "RS256",
  //   "typ": "dpop+jwt",
  //   "jwk": publicKeyJWK
  // }
}
```

### 3. Backend - Authentication Service

**Step 5: Login Processing**

```go
// be/internal/authservice/handler/auth.go
func (h *authHandler) Login(c *fiber.Ctx) error {
  dpopHeader := c.Get("DPoP")
  if dpopHeader != "" {
    // DPoP login path
    resp, err := h.authService.LoginWithDPoP(req, dpopHeader)
  } else {
    // Regular login path
    resp, err := h.authService.Login(req)
  }
}
```

**Step 6: DPoP-bound Token Generation**

```go
// be/internal/authservice/service/auth.go
func (s *authService) LoginWithDPoP(req request.LoginRequest, dpopProofJWT string) {
  // 1. Extract JWK from DPoP proof
  jwk, err := s.extractJWKFromDPoPProof(dpopProofJWT)

  // 2. Compute JWK thumbprint
  jkt, err := s.computeJWKThumbprint(jwk)

  // 3. Create access token with cnf claim
  accessToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
    "sub": userEntity.ID.String(),
    "exp": time.Now().Add(time.Hour * 24).Unix(),
    "cnf": map[string]interface{}{
      "jkt": jkt, // JWK thumbprint binding
    },
  }).SignedString([]byte(authservice.ENV.JWT.Secret))
}
```

### 4. Protected Resource Access

**Step 7: DPoP Middleware Validation**

```go
// be/internal/authservice/middleware/dpop.go
func (m *DPoPMiddleware) RequireDPoP(c *fiber.Ctx) error {
  // 1. Get DPoP header and Authorization header
  dpopHeader := c.Get("DPoP")
  authHeader := c.Get("Authorization") // "DPoP {access_token}"

  // 2. Validate DPoP proof
  dpopProof, err := m.validator.ValidateDPoPProof(dpopHeader, httpMethod, httpURI, accessToken)

  // 3. Validate access token binding
  userID, err := m.validateBoundAccessToken(accessToken, dpopProof)

  // 4. Check JWK thumbprint in cnf claim matches DPoP proof
}
```

**Step 8: DPoP Proof Validation**

```go
// be/internal/authservice/dpop/validator.go
func (v *Validator) ValidateDPoPProof(dpopProofJWT, httpMethod, httpURI string, accessToken string) (*DPoPProof, error) {
  // 1. Parse JWT header and extract JWK
  // 2. Verify JWT signature with public key from JWK
  // 3. Validate claims:
  //    - jti: unique identifier
  //    - htm: HTTP method match
  //    - htu: HTTP URI match
  //    - iat: timestamp validity (5 min skew)
  //    - ath: access token hash match
}
```

## Security Analysis

### ✅ Strengths

1. **Key Management**: Uses IndexedDB for non-extractable private key storage
2. **DPoP Standard Compliance**: Follows RFC 9449 specifications
3. **Security Headers**:
   - `typ: "dpop+jwt"`
   - `alg: "RS256"`
   - JWK in header
4. **Token Binding**: Uses `cnf.jkt` claim to bind token with key
5. **Replay Protection**: Includes `jti` (unique ID) and `iat` validation
6. **Request Binding**: Validates `htm` and `htu`

### ⚠️ Areas for Improvement

| Issue                     | Current State                                      | Recommended Fix                     |
| ------------------------- | -------------------------------------------------- | ----------------------------------- |
| **JTI Replay Protection** | Only checks if JTI exists, doesn't store used JTIs | Implement JTI cache/storage         |
| **Key Rotation**          | No key rotation mechanism                          | Add periodic key rotation           |
| **Clock Skew**            | 5 minutes (too long)                               | Reduce to 1-2 minutes per RFC       |
| **HTTPS Enforcement**     | No HTTPS validation                                | Add HTTPS requirement check         |
| **Error Handling**        | Generic error responses                            | Implement specific DPoP error types |

## Implementation Details

### Current JTI Validation Issue

```go
// be/internal/authservice/dpop/validator.go:106-109
// ⚠️ Current implementation - missing uniqueness check
if claims.JTI == "" {
    return errors.New("jti claim is required")
}
// Missing: Check if JTI was already used (replay protection)
```

### Security Vulnerability Demonstration

#### Before Fix (Vulnerable to Replay Attacks)

![Current State - Vulnerable](before.png)

#### After Fix (Protected Against Replay Attacks)

![Improved State - Secure](after.png)

## Security Improvements

### 1. JTI Replay Protection

```go
// Add interface for JTI management
type JTIStore interface {
    IsUsed(jti string) bool
    MarkAsUsed(jti string, ttl time.Duration) error
    Cleanup() error
}

// Redis implementation
type RedisJTIStore struct {
    client *redis.Client
}

func (r *RedisJTIStore) IsUsed(jti string) bool {
    count, _ := r.client.Exists(ctx, "dpop_jti:"+jti).Result()
    return count > 0
}

func (r *RedisJTIStore) MarkAsUsed(jti string, ttl time.Duration) error {
    return r.client.Set(ctx, "dpop_jti:"+jti, "1", ttl).Err()
}
```

### 2. Enhanced Validator

```go
// Update Validator with JTI store
type Validator struct {
    allowedSkew time.Duration
    jtiStore    JTIStore // Add JTI store
}

func (v *Validator) validateClaims(claims *DPoPClaims, httpMethod, httpURI, accessToken string) error {
    // Validate JTI (must be present and unique)
    if claims.JTI == "" {
        return errors.New("jti claim is required")
    }

    // ⭐ Add replay protection check
    if v.jtiStore.IsUsed(claims.JTI) {
        return errors.New("jti already used - potential replay attack")
    }

    // Mark JTI as used with appropriate TTL
    ttl := v.allowedSkew * 2 // Store for 2x clock skew
    if err := v.jtiStore.MarkAsUsed(claims.JTI, ttl); err != nil {
        return fmt.Errorf("failed to mark jti as used: %w", err)
    }

    // ... rest of validation
}
```

### 3. Key Versioning

```typescript
interface DPoPKeyPair {
  privateKey: CryptoKey;
  publicKey: CryptoKey;
  publicKeyJWK: any;
  version: number; // Add version tracking
  createdAt: number; // Add timestamp
}
```

### 4. HTTPS Enforcement

```typescript
// Add HTTPS validation
if (!url.startsWith("https://") && !url.includes("localhost")) {
  throw new Error("DPoP requires HTTPS");
}
```

### 5. Enhanced Clock Skew

```go
// Reduce clock skew as per RFC recommendation
allowedSkew: 2 * time.Minute
```

### 6. Complete Solution Integration

```go
// be/internal/authservice/app/init.go - Add JTI store initialization
func New() *App {
    client := newClient()

    // Initialize Redis for JTI store
    redisClient := redis.NewClient(&redis.Options{
        Addr: authservice.ENV.Redis.Addr,
    })

    jtiStore := NewRedisJTIStore(redisClient)

    app := fiber.New()
    validate := newValidate()
    middleware := newMiddleware(app, jtiStore) // pass JTI store
    // ...
}

// be/internal/authservice/middleware/dpop.go - update middleware
func NewDPoPMiddleware(jwtSecret string, jtiStore dpop.JTIStore) *DPoPMiddleware {
    return &DPoPMiddleware{
        validator: dpop.NewValidator(jtiStore), // pass JTI store
        jwtSecret: jwtSecret,
    }
}
```

### 7. Monitoring & Logging

```go
// Add metrics for DPoP validation
func (m *DPoPMiddleware) logDPoPValidation(result string, userID string) {
    log.WithFields(log.Fields{
        "event": "dpop_validation",
        "result": result,
        "user_id": userID,
    }).Info("DPoP validation completed")
}
```

## Setup Instructions

### Frontend Setup

```bash
cd fe
npm install
npm run dev
```

### Backend Setup

```bash
cd be
go mod tidy
go run cmd/authservice/main.go
```

### Environment Variables

```bash
# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=admin
DB_PASSWORD=password
DB_NAME=auth-service

# JWT
JWT_SECRET=your-secret-key

# Server
SERVER_PORT=8080

# Redis (for JTI store)
REDIS_ADDR=localhost:6379
```

## Priority Improvements for Production

1. **🚨 JTI Replay Protection** - Critical security fix
2. **Clock Skew Reduction** - Reduce from 5 minutes to 1-2 minutes
3. **Key Rotation** - Implement automatic key rotation mechanism
4. **Rate Limiting** - Add rate limiting for DPoP requests
5. **Monitoring** - Enhanced logging and metrics

## Conclusion

This implementation provides a solid foundation for DPoP authentication and closely follows RFC 9449 standards. However, adding JTI replay protection would make the system production-ready and significantly more secure.

The current implementation is excellent for learning and demonstration purposes, with clear separation of concerns and proper security practices in most areas.
