package jwt

import (
	"errors"
	"fmt"
	"strconv"
	"time"

	jwtlib "github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/halogold/halogold-backend/internal/domain/entity"
	"github.com/halogold/halogold-backend/internal/domain/valueobject"
)

const (
	// accessTokenType marks JWTs accepted by authentication middleware.
	accessTokenType = "access"
	// refreshTokenType marks JWTs accepted only by refresh and logout workflows.
	refreshTokenType = "refresh"
)

// claims is the adapter-specific JWT payload. It is intentionally private so
// the external JWT library and serialized claim names do not enter the domain.
type claims struct {
	Role      string `json:"role"`
	TokenType string `json:"token_type"`
	jwtlib.RegisteredClaims
}

// TokenService adapts the golang-jwt library to the application's TokenService
// port using separate secrets and lifetimes for access and refresh tokens.
type TokenService struct {
	issuer          string
	accessSecret    []byte
	refreshSecret   []byte
	accessDuration  time.Duration
	refreshDuration time.Duration
	now             func() time.Time
}

// New creates a JWT token service with explicit issuer, secrets, and token
// lifetimes. Configuration validation guarantees that the secrets are distinct.
func New(issuer, accessSecret, refreshSecret string, accessDuration, refreshDuration time.Duration) *TokenService {
	return &TokenService{
		issuer: issuer, accessSecret: []byte(accessSecret), refreshSecret: []byte(refreshSecret),
		accessDuration: accessDuration, refreshDuration: refreshDuration, now: time.Now,
	}
}

// GeneratePair creates independently signed access and refresh JWTs with
// different token types, expirations, signing secrets, and unique identifiers.
func (s *TokenService) GeneratePair(user entity.User) (entity.TokenPair, error) {
	now := s.now().UTC()
	accessExpires := now.Add(s.accessDuration)
	refreshExpires := now.Add(s.refreshDuration)
	accessJTI := uuid.NewString()
	refreshJTI := uuid.NewString()

	access, err := s.sign(user, accessTokenType, accessJTI, now, accessExpires, s.accessSecret)
	if err != nil {
		return entity.TokenPair{}, err
	}
	refresh, err := s.sign(user, refreshTokenType, refreshJTI, now, refreshExpires, s.refreshSecret)
	if err != nil {
		return entity.TokenPair{}, err
	}
	return entity.TokenPair{
		AccessToken: access, RefreshToken: refresh, TokenType: "Bearer",
		AccessExpiresAt: accessExpires, RefreshExpiresAt: refreshExpires, RefreshJTI: refreshJTI,
	}, nil
}

// ParseAccessToken validates signature, issuer, algorithm, expiry, type, user,
// and role before returning transport-independent token claims.
func (s *TokenService) ParseAccessToken(rawToken string) (entity.TokenClaims, error) {
	return s.parse(rawToken, accessTokenType, s.accessSecret)
}

// ParseRefreshToken validates signature, issuer, algorithm, expiry, type, user,
// and role before returning transport-independent token claims.
func (s *TokenService) ParseRefreshToken(rawToken string) (entity.TokenClaims, error) {
	return s.parse(rawToken, refreshTokenType, s.refreshSecret)
}

// sign builds registered and custom claims and signs them with HMAC-SHA256.
func (s *TokenService) sign(user entity.User, tokenType, jti string, issuedAt, expiresAt time.Time, secret []byte) (string, error) {
	payload := claims{
		Role: string(user.Role), TokenType: tokenType,
		RegisteredClaims: jwtlib.RegisteredClaims{
			Issuer: s.issuer, Subject: strconv.FormatInt(user.ID, 10), ID: jti,
			IssuedAt: jwtlib.NewNumericDate(issuedAt), ExpiresAt: jwtlib.NewNumericDate(expiresAt),
		},
	}
	token := jwtlib.NewWithClaims(jwtlib.SigningMethodHS256, payload)
	return token.SignedString(secret)
}

// parse applies all cryptographic and semantic token checks, then maps adapter
// claims into the core TokenClaims entity.
func (s *TokenService) parse(rawToken, expectedType string, secret []byte) (entity.TokenClaims, error) {
	parsed, err := jwtlib.ParseWithClaims(rawToken, &claims{}, func(token *jwtlib.Token) (any, error) {
		if token.Method.Alg() != jwtlib.SigningMethodHS256.Alg() {
			return nil, fmt.Errorf("unexpected signing method: %s", token.Method.Alg())
		}
		return secret, nil
	}, jwtlib.WithIssuer(s.issuer), jwtlib.WithValidMethods([]string{jwtlib.SigningMethodHS256.Alg()}), jwtlib.WithExpirationRequired())
	if err != nil {
		return entity.TokenClaims{}, err
	}

	payload, ok := parsed.Claims.(*claims)
	if !ok || !parsed.Valid {
		return entity.TokenClaims{}, errors.New("invalid token claims")
	}
	if payload.TokenType != expectedType {
		return entity.TokenClaims{}, errors.New("invalid token type")
	}

	userID, err := strconv.ParseInt(payload.Subject, 10, 64)
	if err != nil || userID <= 0 {
		return entity.TokenClaims{}, errors.New("invalid token subject")
	}
	role, ok := valueobject.ParseRole(payload.Role)
	if !ok {
		return entity.TokenClaims{}, errors.New("invalid token role")
	}
	if payload.ExpiresAt == nil {
		return entity.TokenClaims{}, errors.New("missing token expiration")
	}

	return entity.TokenClaims{
		UserID: userID, Role: role, TokenType: payload.TokenType,
		JTI: payload.ID, ExpiresAt: payload.ExpiresAt.Time,
	}, nil
}
