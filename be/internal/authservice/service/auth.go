package service

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"
	"token-golang/internal/authservice"
	"token-golang/internal/authservice/api/request"
	"token-golang/internal/authservice/api/response"
	"token-golang/internal/authservice/repository"
	"token-golang/pkg"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

type AuthService interface {
	Login(req request.LoginRequest) (response.LoginResponse, *pkg.ErrorResponse)
	LoginWithDPoP(req request.LoginRequest, dpopProofJWT string) (response.DPoPLoginResponse, *pkg.ErrorResponse)
	Register(req request.RegisterRequest) (response.RegisterResponse, *pkg.ErrorResponse)
}

type authService struct {
	userRepository repository.UserRepository
}

func NewAuthService(
	userRepository repository.UserRepository,
) AuthService {
	return &authService{
		userRepository: userRepository,
	}
}

// Existing Login method (kept for backward compatibility)
func (s *authService) Login(req request.LoginRequest) (response.LoginResponse, *pkg.ErrorResponse) {
	userEntity, err := s.userRepository.FindByUsername(req.Username)
	if err != nil {
		return response.LoginResponse{}, pkg.NewErrorResponse(fiber.StatusInternalServerError, err)
	}

	if userEntity.Password != req.Password {
		return response.LoginResponse{}, pkg.NewErrorResponse(fiber.StatusUnauthorized, errors.New("invalid password"))
	}

	accessToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": userEntity.ID,
		"exp": time.Now().Add(time.Hour * 24).Unix(),
	}).SignedString([]byte(authservice.ENV.JWT.Secret))
	if err != nil {
		return response.LoginResponse{}, pkg.NewErrorResponse(fiber.StatusInternalServerError, err)
	}

	refreshToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": userEntity.ID,
		"exp": time.Now().Add(time.Hour * 24 * 7).Unix(),
	}).SignedString([]byte(authservice.ENV.JWT.Secret))
	if err != nil {
		return response.LoginResponse{}, pkg.NewErrorResponse(fiber.StatusInternalServerError, err)
	}

	return response.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		StatusCode:   fiber.StatusOK,
	}, nil
}

// New LoginWithDPoP method that supports DPoP
func (s *authService) LoginWithDPoP(req request.LoginRequest, dpopProofJWT string) (response.DPoPLoginResponse, *pkg.ErrorResponse) {
	userEntity, err := s.userRepository.FindByUsername(req.Username)
	if err != nil {
		return response.DPoPLoginResponse{}, pkg.NewErrorResponse(fiber.StatusInternalServerError, err)
	}

	if userEntity.Password != req.Password {
		return response.DPoPLoginResponse{}, pkg.NewErrorResponse(fiber.StatusUnauthorized, errors.New("invalid password"))
	}

	// Extract public key from DPoP proof
	jwk, err := s.extractJWKFromDPoPProof(dpopProofJWT)
	if err != nil {
		return response.DPoPLoginResponse{}, pkg.NewErrorResponse(fiber.StatusBadRequest, err)
	}

	// Compute JWK thumbprint for token binding
	jkt, err := s.computeJWKThumbprint(jwk)
	if err != nil {
		return response.DPoPLoginResponse{}, pkg.NewErrorResponse(fiber.StatusInternalServerError, err)
	}

	// Create DPoP-bound access token
	accessToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": userEntity.ID.String(),
		"exp": time.Now().Add(time.Hour * 24).Unix(),
		"cnf": map[string]interface{}{
			"jkt": jkt,
		},
	}).SignedString([]byte(authservice.ENV.JWT.Secret))
	if err != nil {
		return response.DPoPLoginResponse{}, pkg.NewErrorResponse(fiber.StatusInternalServerError, err)
	}

	// Create refresh token (also bound to DPoP key)
	refreshToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": userEntity.ID.String(),
		"exp": time.Now().Add(time.Hour * 24 * 7).Unix(),
		"cnf": map[string]interface{}{
			"jkt": jkt,
		},
	}).SignedString([]byte(authservice.ENV.JWT.Secret))
	if err != nil {
		return response.DPoPLoginResponse{}, pkg.NewErrorResponse(fiber.StatusInternalServerError, err)
	}

	return response.DPoPLoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "DPoP",
		ExpiresIn:    3600,
		StatusCode:   fiber.StatusOK,
	}, nil
}

func (s *authService) Register(req request.RegisterRequest) (response.RegisterResponse, *pkg.ErrorResponse) {
	userEntity := req.ToEntity()

	if err := s.userRepository.Create(&userEntity); err != nil {
		return response.RegisterResponse{}, pkg.NewErrorResponse(fiber.StatusInternalServerError, err)
	}

	return response.RegisterResponse{
		StatusCode: fiber.StatusCreated,
	}, nil
}

// extractJWKFromDPoPProof extracts the JWK from the DPoP proof header
func (s *authService) extractJWKFromDPoPProof(dpopProofJWT string) (map[string]interface{}, error) {
	// Split JWT into parts
	parts := strings.Split(dpopProofJWT, ".")
	if len(parts) != 3 {
		return nil, errors.New("invalid JWT format")
	}

	// Decode header
	headerBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, err
	}

	var header map[string]interface{}
	if err := json.Unmarshal(headerBytes, &header); err != nil {
		return nil, err
	}

	jwk, ok := header["jwk"].(map[string]interface{})
	if !ok {
		return nil, errors.New("missing or invalid JWK in DPoP proof header")
	}

	return jwk, nil
}

// computeJWKThumbprint computes JWK thumbprint according to RFC 7638
func (s *authService) computeJWKThumbprint(jwk map[string]interface{}) (string, error) {
	// For RSA keys, create canonical JWK with only required fields
	canonicalJWK := map[string]interface{}{
		"kty": jwk["kty"],
		"n":   jwk["n"],
		"e":   jwk["e"],
	}

	jsonBytes, err := json.Marshal(canonicalJWK)
	if err != nil {
		return "", err
	}

	// Compute SHA-256 hash
	hash := sha256.Sum256(jsonBytes)

	// Encode as base64url
	return base64.RawURLEncoding.EncodeToString(hash[:]), nil
}
