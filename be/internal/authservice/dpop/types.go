package dpop

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// DPoPClaims represents the claims in a DPoP proof JWT
type DPoPClaims struct {
	JTI string `json:"jti"`           // Unique identifier for the JWT
	HTM string `json:"htm"`           // HTTP method
	HTU string `json:"htu"`           // HTTP URI
	IAT int64  `json:"iat"`           // Issued at
	ATH string `json:"ath,omitempty"` // Access token hash (for bound access tokens)
	jwt.RegisteredClaims
}

// DPoPHeader represents the header of a DPoP proof JWT
type DPoPHeader struct {
	ALG string      `json:"alg"` // Algorithm (must be RS256)
	TYP string      `json:"typ"` // Type (must be "dpop+jwt")
	JWK interface{} `json:"jwk"` // JSON Web Key (public key)
}

// DPoPProof represents a validated DPoP proof
type DPoPProof struct {
	JTI       string
	HTM       string
	HTU       string
	IAT       time.Time
	ATH       string
	PublicKey interface{}
	JWK       map[string]interface{}
}

// BoundAccessToken represents an access token bound to a DPoP key
type BoundAccessToken struct {
	Token     string
	PublicKey interface{}
	JWK       map[string]interface{}
	ExpiresAt time.Time
	UserID    string
}
