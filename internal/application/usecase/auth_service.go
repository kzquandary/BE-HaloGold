package usecase

import (
	"context"
	"strings"
	"time"

	"github.com/halogold/halogold-backend/internal/application/port/inbound"
	"github.com/halogold/halogold-backend/internal/application/port/outbound"
	"github.com/halogold/halogold-backend/internal/domain/apperror"
	"github.com/halogold/halogold-backend/internal/domain/entity"
	"github.com/halogold/halogold-backend/internal/domain/valueobject"
)

// AuthService implements authentication business workflows. It depends only on
// application ports, so persistence, hashing, token format, and logging adapters
// can be replaced without changing this service.
type AuthService struct {
	users         outbound.UserRepository
	refreshTokens outbound.RefreshTokenRepository
	registration  outbound.AuthUnitOfWork
	passwords     outbound.PasswordHasher
	tokens        outbound.TokenService
	logger        outbound.Logger
	now           func() time.Time
}

// NewAuthService creates an authentication service with explicit outbound ports.
func NewAuthService(
	users outbound.UserRepository,
	refresh outbound.RefreshTokenRepository,
	registration outbound.AuthUnitOfWork,
	passwords outbound.PasswordHasher,
	tokens outbound.TokenService,
	logger outbound.Logger,
) *AuthService {
	return &AuthService{
		users: users, refreshTokens: refresh, registration: registration,
		passwords: passwords, tokens: tokens, logger: logger, now: time.Now,
	}
}

// Register validates and normalizes registration data, hashes the password,
// atomically persists the user and refresh-token record, and returns an active session.
func (s *AuthService) Register(ctx context.Context, command inbound.RegisterCommand) (inbound.AuthResult, error) {
	// Normalize identity fields before validation and persistence so uniqueness
	// checks are deterministic across casing and surrounding whitespace.
	command.Name = strings.TrimSpace(command.Name)
	command.Email = normalizeEmail(command.Email)
	if command.Name == "" || command.Email == "" || len(command.Password) < 8 {
		return inbound.AuthResult{}, apperror.New(
			apperror.CodeValidation,
			"name, email, and password of at least 8 characters are required",
		)
	}

	// Password hashing is delegated to an outbound port; the application layer
	// never stores or logs the plaintext password.
	passwordHash, err := s.passwords.Hash(command.Password)
	if err != nil {
		return inbound.AuthResult{}, apperror.Wrap(apperror.CodeInternal, "failed to secure password", err)
	}
	user := entity.User{
		Name: command.Name, Email: command.Email,
		PasswordHash: passwordHash, Role: valueobject.RoleUser,
	}

	// User creation and initial session creation form one consistency boundary.
	// If either insert fails, the PostgreSQL adapter rolls back both records.
	var pair entity.TokenPair
	err = s.registration.WithinRegistration(ctx, func(
		users outbound.UserRepository,
		refresh outbound.RefreshTokenRepository,
	) error {
		if err := users.Create(ctx, &user); err != nil {
			return err
		}
		generated, err := s.tokens.GeneratePair(user)
		if err != nil {
			return apperror.Wrap(apperror.CodeInternal, "failed to generate token pair", err)
		}
		record := entity.RefreshToken{
			UserID: user.ID, TokenHash: hashToken(generated.RefreshToken),
			JTI: generated.RefreshJTI, ExpiresAt: generated.RefreshExpiresAt,
		}
		if err := refresh.Create(ctx, &record); err != nil {
			return err
		}
		pair = generated
		return nil
	})
	if err != nil {
		if isAppCode(err, apperror.CodeConflict) {
			return inbound.AuthResult{}, apperror.New(apperror.CodeConflict, "email is already registered")
		}
		return inbound.AuthResult{}, apperror.Wrap(apperror.CodeInternal, "failed to register user", err)
	}

	s.logger.Info(ctx, "user registered", map[string]any{"user_id": user.ID, "role": user.Role})
	return inbound.AuthResult{User: user, Token: pair}, nil
}

// Login verifies normalized credentials, creates a persisted refresh-token
// session, and returns access and refresh tokens.
func (s *AuthService) Login(ctx context.Context, command inbound.LoginCommand) (inbound.AuthResult, error) {
	command.Email = normalizeEmail(command.Email)
	user, err := s.users.FindByEmail(ctx, command.Email)
	if err != nil {
		// The response intentionally does not reveal whether the email exists.
		if isAppCode(err, apperror.CodeNotFound) {
			s.logger.Warn(ctx, "login rejected", map[string]any{"reason": "invalid_credentials"})
			return inbound.AuthResult{}, apperror.New(apperror.CodeInvalidCredentials, "invalid email or password")
		}
		return inbound.AuthResult{}, apperror.Wrap(apperror.CodeInternal, "failed to load user", err)
	}
	if err := s.passwords.Compare(user.PasswordHash, command.Password); err != nil {
		s.logger.Warn(ctx, "login rejected", map[string]any{"user_id": user.ID, "reason": "invalid_credentials"})
		return inbound.AuthResult{}, apperror.New(apperror.CodeInvalidCredentials, "invalid email or password")
	}

	pair, err := s.issueTokenPair(ctx, s.refreshTokens, user)
	if err != nil {
		return inbound.AuthResult{}, err
	}
	s.logger.Info(ctx, "user login successful", map[string]any{"user_id": user.ID, "role": user.Role})
	return inbound.AuthResult{User: user, Token: pair}, nil
}

// Refresh validates a refresh token, verifies its database session, rotates it
// atomically, and returns a new token pair.
func (s *AuthService) Refresh(ctx context.Context, rawToken string) (entity.TokenPair, error) {
	// First validate cryptographic claims and token type through the token port.
	claims, err := s.tokens.ParseRefreshToken(rawToken)
	if err != nil {
		return entity.TokenPair{}, apperror.New(apperror.CodeInvalidToken, "invalid or expired refresh token")
	}

	// Only a SHA-256 digest is used for database lookup; plaintext refresh tokens
	// are never persisted.
	oldHash := hashToken(rawToken)
	stored, err := s.refreshTokens.FindActiveByHash(ctx, oldHash)
	if err != nil {
		if isAppCode(err, apperror.CodeNotFound) {
			return entity.TokenPair{}, apperror.New(apperror.CodeRefreshTokenRevoked, "refresh token is revoked or unknown")
		}
		return entity.TokenPair{}, apperror.Wrap(apperror.CodeInternal, "failed to verify refresh token", err)
	}

	// Match database metadata with signed claims to reject replay, expiry, and
	// token substitution attacks.
	now := s.now().UTC()
	if stored.IsRevoked() || stored.IsExpired(now) || stored.UserID != claims.UserID || stored.JTI != claims.JTI {
		return entity.TokenPair{}, apperror.New(apperror.CodeRefreshTokenRevoked, "refresh token is revoked or expired")
	}
	user, err := s.users.FindByID(ctx, claims.UserID)
	if err != nil {
		if isAppCode(err, apperror.CodeNotFound) {
			return entity.TokenPair{}, apperror.New(apperror.CodeUnauthorized, "user is no longer available")
		}
		return entity.TokenPair{}, apperror.Wrap(apperror.CodeInternal, "failed to load user", err)
	}

	pair, err := s.tokens.GeneratePair(user)
	if err != nil {
		return entity.TokenPair{}, apperror.Wrap(apperror.CodeInternal, "failed to generate token pair", err)
	}
	replacement := entity.RefreshToken{
		UserID: user.ID, TokenHash: hashToken(pair.RefreshToken),
		JTI: pair.RefreshJTI, ExpiresAt: pair.RefreshExpiresAt,
	}
	if err := s.refreshTokens.Rotate(ctx, oldHash, &replacement, now); err != nil {
		if isAppCode(err, apperror.CodeRefreshTokenRevoked) {
			return entity.TokenPair{}, apperror.New(apperror.CodeRefreshTokenRevoked, "refresh token has already been used")
		}
		return entity.TokenPair{}, apperror.Wrap(apperror.CodeInternal, "failed to rotate refresh token", err)
	}

	s.logger.Info(ctx, "refresh token rotated", map[string]any{"user_id": user.ID})
	return pair, nil
}

// Logout validates token ownership and revokes the persisted refresh-token
// record. Repeating logout for an already removed session is treated as success.
func (s *AuthService) Logout(ctx context.Context, userID int64, rawToken string) error {
	if strings.TrimSpace(rawToken) == "" {
		return apperror.New(apperror.CodeValidation, "refresh_token is required")
	}
	claims, err := s.tokens.ParseRefreshToken(rawToken)
	if err != nil || claims.UserID != userID {
		return apperror.New(apperror.CodeInvalidToken, "invalid refresh token")
	}
	if err := s.refreshTokens.Revoke(ctx, hashToken(rawToken), s.now().UTC()); err != nil {
		if isAppCode(err, apperror.CodeNotFound) {
			return nil
		}
		return apperror.Wrap(apperror.CodeInternal, "failed to revoke refresh token", err)
	}
	s.logger.Info(ctx, "user logged out", map[string]any{"user_id": userID})
	return nil
}

// GetProfile loads the authenticated user's current profile.
func (s *AuthService) GetProfile(ctx context.Context, userID int64) (entity.User, error) {
	user, err := s.users.FindByID(ctx, userID)
	if err != nil {
		if isAppCode(err, apperror.CodeNotFound) {
			return entity.User{}, apperror.New(apperror.CodeNotFound, "user not found")
		}
		return entity.User{}, apperror.Wrap(apperror.CodeInternal, "failed to load user", err)
	}
	return user, nil
}

// issueTokenPair creates and persists a new refresh-token session. It is shared
// by login and other non-registration session creation paths.
func (s *AuthService) issueTokenPair(
	ctx context.Context,
	repository outbound.RefreshTokenRepository,
	user entity.User,
) (entity.TokenPair, error) {
	pair, err := s.tokens.GeneratePair(user)
	if err != nil {
		return entity.TokenPair{}, apperror.Wrap(apperror.CodeInternal, "failed to generate token pair", err)
	}
	record := entity.RefreshToken{
		UserID: user.ID, TokenHash: hashToken(pair.RefreshToken),
		JTI: pair.RefreshJTI, ExpiresAt: pair.RefreshExpiresAt,
	}
	if err := repository.Create(ctx, &record); err != nil {
		return entity.TokenPair{}, apperror.Wrap(apperror.CodeInternal, "failed to persist refresh token", err)
	}
	return pair, nil
}
