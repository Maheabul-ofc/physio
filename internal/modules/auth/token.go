package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	accessTokenIssuer   = "physio-backend"
	accessTokenAudience = "physio-api"
	accessTokenType     = "access"
)

type TokenManager struct {
	secretKey             string
	accessTokenTTLMinutes int
}

func NewTokenManager(secretKey string, accessTokenTTLMinutes int) *TokenManager {
	return &TokenManager{
		secretKey:             secretKey,
		accessTokenTTLMinutes: accessTokenTTLMinutes,
	}
}

type CustomClaims struct {
	SessionID    string   `json:"sid"`
	PrimaryRole  string   `json:"primary_role"`
	Roles        []string `json:"roles"`
	AuthStrength string   `json:"auth_strength"`
	TokenType    string   `json:"token_type"`

	jwt.RegisteredClaims
}

func (tm *TokenManager) GenerateAccessToken(
	userID string,
	sessionID string,
	primaryRole string,
	roles []string,
	authStrength string,
) (string, int, error) {
	now := time.Now()
	exp := now.Add(time.Duration(tm.accessTokenTTLMinutes) * time.Minute)

	claims := CustomClaims{
		SessionID:    sessionID,
		PrimaryRole:  primaryRole,
		Roles:        roles,
		AuthStrength: authStrength,
		TokenType:    accessTokenType,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID,
			ExpiresAt: jwt.NewNumericDate(exp),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			Issuer:    accessTokenIssuer,
			Audience:  jwt.ClaimStrings{accessTokenAudience},
		},
	}

	// SECURITY NOTE:
	// This token manager currently uses HMAC-SHA256 (symmetric cryptography).
	// For monolith setups, this is appropriate and simple.
	// If the system grows and splits into multiple independent microservices,
	// consider migrating to RS256/ES256 (asymmetric cryptography).
	// Under asymmetric signing, only the auth service will need the private key
	// to sign tokens, while verifying services only need the public key to
	// validate them, reducing the blast radius of a key compromise.
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenString, err := token.SignedString([]byte(tm.secretKey))
	if err != nil {
		return "", 0, fmt.Errorf("failed to sign access token: %w", err)
	}

	return tokenString, tm.accessTokenTTLMinutes * 60, nil
}

func (tm *TokenManager) ValidateAccessToken(tokenString string) (*CustomClaims, error) {
	claims := &CustomClaims{}

	token, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(token *jwt.Token) (any, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}

			return []byte(tm.secretKey), nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(accessTokenIssuer),
		jwt.WithAudience(accessTokenAudience),
		jwt.WithExpirationRequired(),
	)

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrAccessTokenExpired
		}

		return nil, ErrAccessTokenInvalid
	}

	if token == nil || !token.Valid {
		return nil, ErrAccessTokenInvalid
	}

	if claims.TokenType != accessTokenType {
		return nil, ErrAccessTokenInvalid
	}

	if claims.Subject == "" || claims.SessionID == "" {
		return nil, ErrAccessTokenInvalid
	}

	return claims, nil
}

// GenerateRefreshToken generates a secure random opaque token.
// This raw token is returned to the client only once.
func GenerateRefreshToken() (string, error) {
	b := make([]byte, 32)

	if _, err := rand.Read(b); err != nil {
		return "", err
	}

	return hex.EncodeToString(b), nil
}

// HashRefreshToken creates a SHA-256 hash of the refresh token for DB storage.
// Store only this hash in user_sessions.refresh_token_hash.
func HashRefreshToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}