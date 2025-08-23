package middleware

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log"
	"strings"
	"token-golang/internal/authservice/dpop"
	"token-golang/pkg"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

type DPoPMiddleware struct {
	validator *dpop.Validator
	jwtSecret string
}

func NewDPoPMiddleware(jwtSecret string) *DPoPMiddleware {
	return &DPoPMiddleware{
		validator: dpop.NewValidator(),
		jwtSecret: jwtSecret,
	}
}

// RequireDPoP middleware that validates DPoP proof for protected endpoints
func (m *DPoPMiddleware) RequireDPoP(c *fiber.Ctx) error {
	// Get DPoP header
	dpopHeader := c.Get("DPoP")
	if dpopHeader == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(pkg.NewErrorResponse(
			fiber.StatusUnauthorized,
			errors.New("DPoP header is required"),
		))
	}

	// Get Authorization header
	authHeader := c.Get("Authorization")
	if authHeader == "" || !strings.HasPrefix(authHeader, "DPoP ") {
		return c.Status(fiber.StatusUnauthorized).JSON(pkg.NewErrorResponse(
			fiber.StatusUnauthorized,
			errors.New("DPoP authorization header is required"),
		))
	}

	accessToken := strings.TrimPrefix(authHeader, "DPoP ")

	// Construct the HTTP URI
	httpURI := string(c.Request().URI().FullURI())
	httpMethod := c.Method()

	// Validate DPoP proof
	dpopProof, err := m.validator.ValidateDPoPProof(dpopHeader, httpMethod, httpURI, accessToken)
	if err != nil {
		log.Printf("DPoP validation failed: %v", err)
		return c.Status(fiber.StatusUnauthorized).JSON(pkg.NewErrorResponse(
			fiber.StatusUnauthorized,
			errors.New("invalid DPoP proof"),
		))
	}

	// Validate the access token and ensure it's bound to the DPoP key
	userID, err := m.validateBoundAccessToken(accessToken, dpopProof)
	if err != nil {
		log.Printf("Access token validation failed: %v", err)
		return c.Status(fiber.StatusUnauthorized).JSON(pkg.NewErrorResponse(
			fiber.StatusUnauthorized,
			errors.New("invalid access token"),
		))
	}

	// Store validated information in context
	c.Locals("dpop_proof", dpopProof)
	c.Locals("user_id", userID)
	c.Locals("access_token", accessToken)

	return c.Next()
}

// validateBoundAccessToken validates that the access token is bound to the DPoP key
func (m *DPoPMiddleware) validateBoundAccessToken(accessToken string, dpopProof *dpop.DPoPProof) (string, error) {
	// Parse the access token
	token, err := jwt.Parse(accessToken, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(m.jwtSecret), nil
	})

	if err != nil {
		return "", err
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return "", errors.New("invalid token claims")
	}

	// Extract user ID
	userID, ok := claims["sub"].(string)
	if !ok {
		return "", errors.New("missing subject claim")
	}

	// Check if token contains DPoP binding (cnf claim with jkt)
	if cnf, exists := claims["cnf"]; exists {
		cnfMap, ok := cnf.(map[string]interface{})
		if !ok {
			return "", errors.New("invalid cnf claim format")
		}

		expectedJKT, ok := cnfMap["jkt"].(string)
		if !ok {
			return "", errors.New("missing jkt in cnf claim")
		}

		// Compute JWK thumbprint from DPoP proof
		actualJKT, err := m.computeJWKThumbprint(dpopProof.JWK)
		if err != nil {
			return "", err
		}

		if expectedJKT != actualJKT {
			return "", errors.New("DPoP key binding mismatch")
		}
	}

	return userID, nil
}

// computeJWKThumbprint computes the JWK thumbprint according to RFC 7638
func (m *DPoPMiddleware) computeJWKThumbprint(jwk map[string]interface{}) (string, error) {
	// For RSA keys, include only kty, n, and e
	thumbprintJWK := map[string]interface{}{
		"kty": jwk["kty"],
		"n":   jwk["n"],
		"e":   jwk["e"],
	}

	jsonBytes, err := json.Marshal(thumbprintJWK)
	if err != nil {
		return "", err
	}

	// Compute SHA-256 hash
	hash := sha256.Sum256(jsonBytes)

	// Encode as base64url
	return base64.RawURLEncoding.EncodeToString(hash[:]), nil
}
