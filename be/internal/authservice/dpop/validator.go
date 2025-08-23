package dpop

import (
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Validator struct {
	allowedSkew time.Duration
}

func NewValidator() *Validator {
	return &Validator{
		allowedSkew: 5 * time.Minute, // Allow 5 minutes clock skew
	}
}

// ValidateDPoPProof validates a DPoP proof JWT
func (v *Validator) ValidateDPoPProof(dpopProofJWT, httpMethod, httpURI string, accessToken string) (*DPoPProof, error) {
	// Split JWT into parts
	parts := strings.Split(dpopProofJWT, ".")
	if len(parts) != 3 {
		return nil, fmt.Errorf("malformed DPoP proof JWT")
	}

	// Extract header
	headerBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, fmt.Errorf("failed to decode DPoP proof header: %w", err)
	}

	var header DPoPHeader
	if err := json.Unmarshal(headerBytes, &header); err != nil {
		return nil, fmt.Errorf("failed to unmarshal DPoP proof header: %w", err)
	}

	// Validate header
	if header.ALG != "RS256" {
		return nil, fmt.Errorf("invalid algorithm: expected RS256, got %s", header.ALG)
	}
	if header.TYP != "dpop+jwt" {
		return nil, fmt.Errorf("invalid type: expected dpop+jwt, got %s", header.TYP)
	}

	// Extract public key from JWK
	jwkBytes, err := json.Marshal(header.JWK)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal JWK: %w", err)
	}

	var jwk map[string]interface{}
	if err := json.Unmarshal(jwkBytes, &jwk); err != nil {
		return nil, fmt.Errorf("failed to unmarshal JWK: %w", err)
	}

	publicKey, err := v.jwkToRSAPublicKey(jwk)
	if err != nil {
		return nil, fmt.Errorf("failed to extract public key from JWK: %w", err)
	}

	// Parse and verify the JWT with the extracted public key
	token, err := jwt.ParseWithClaims(dpopProofJWT, &DPoPClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return publicKey, nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to verify DPoP proof: %w", err)
	}

	claims, ok := token.Claims.(*DPoPClaims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid DPoP proof claims")
	}

	// Validate claims
	if err := v.validateClaims(claims, httpMethod, httpURI, accessToken); err != nil {
		return nil, fmt.Errorf("invalid DPoP proof claims: %w", err)
	}

	return &DPoPProof{
		JTI:       claims.JTI,
		HTM:       claims.HTM,
		HTU:       claims.HTU,
		IAT:       time.Unix(claims.IAT, 0),
		ATH:       claims.ATH,
		PublicKey: publicKey,
		JWK:       jwk,
	}, nil
}

// validateClaims validates the DPoP proof claims
func (v *Validator) validateClaims(claims *DPoPClaims, httpMethod, httpURI, accessToken string) error {
	// Validate JTI (must be present and unique)
	if claims.JTI == "" {
		return errors.New("jti claim is required")
	}

	// Validate HTM (HTTP method)
	if strings.ToUpper(claims.HTM) != strings.ToUpper(httpMethod) {
		return fmt.Errorf("htm claim mismatch: expected %s, got %s", httpMethod, claims.HTM)
	}

	// Validate HTU (HTTP URI)
	if claims.HTU != httpURI {
		return fmt.Errorf("htu claim mismatch: expected %s, got %s", httpURI, claims.HTU)
	}

	// Validate IAT (issued at time)
	issuedAt := time.Unix(claims.IAT, 0)
	now := time.Now()
	if issuedAt.After(now.Add(v.allowedSkew)) {
		return fmt.Errorf("DPoP proof issued in the future")
	}
	if issuedAt.Before(now.Add(-v.allowedSkew)) {
		return fmt.Errorf("DPoP proof too old")
	}

	// Validate ATH (access token hash) if access token is provided
	if accessToken != "" {
		expectedATH := v.computeAccessTokenHash(accessToken)
		if claims.ATH != expectedATH {
			return fmt.Errorf("ath claim mismatch: access token hash does not match")
		}
	}

	return nil
}

// computeAccessTokenHash computes the SHA-256 hash of the access token
func (v *Validator) computeAccessTokenHash(accessToken string) string {
	hash := sha256.Sum256([]byte(accessToken))
	return hex.EncodeToString(hash[:])
}

// jwkToRSAPublicKey converts a JWK to an RSA public key
func (v *Validator) jwkToRSAPublicKey(jwk map[string]interface{}) (*rsa.PublicKey, error) {
	kty, ok := jwk["kty"].(string)
	if !ok || kty != "RSA" {
		return nil, errors.New("JWK must be an RSA key")
	}

	nStr, ok := jwk["n"].(string)
	if !ok {
		return nil, errors.New("missing 'n' parameter in RSA JWK")
	}

	eStr, ok := jwk["e"].(string)
	if !ok {
		return nil, errors.New("missing 'e' parameter in RSA JWK")
	}

	// Decode base64url encoded values
	nBytes, err := base64.RawURLEncoding.DecodeString(nStr)
	if err != nil {
		return nil, fmt.Errorf("failed to decode 'n' parameter: %w", err)
	}

	eBytes, err := base64.RawURLEncoding.DecodeString(eStr)
	if err != nil {
		return nil, fmt.Errorf("failed to decode 'e' parameter: %w", err)
	}

	// Convert to big integers
	n := new(big.Int).SetBytes(nBytes)
	e := new(big.Int).SetBytes(eBytes)

	return &rsa.PublicKey{
		N: n,
		E: int(e.Int64()),
	}, nil
}
