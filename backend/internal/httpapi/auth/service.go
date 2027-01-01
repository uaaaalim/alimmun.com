package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"time"

	"gorm.io/gorm"
)

var ErrInvalidCredentials = errors.New("invalid credentials")

type Service struct {
	repository        *Repository
	dummyPasswordHash string
}

func NewService(repository *Repository) *Service {
	return &Service{
		repository:        repository,
		dummyPasswordHash: hashPassword("dummy-password-for-login-check"),
	}
}

func (s *Service) Authenticate(ctx context.Context, username, password string) (User, error) {
	user, err := s.repository.FindByUsername(ctx, username)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		_ = verifyPassword(password, s.dummyPasswordHash)
		return User{}, ErrInvalidCredentials
	}
	if err != nil {
		return User{}, err
	}

	if !verifyPassword(password, user.PasswordHash) {
		return User{}, ErrInvalidCredentials
	}
	return user, nil
}

func (s *Service) CreateSession(ctx context.Context, userID, userAgent, ipAddress string) (Session, string, error) {
	secret := make([]byte, 32)
	_, _ = rand.Read(secret)

	token := base64.RawURLEncoding.EncodeToString(secret)
	tokenHash := sha256.Sum256([]byte(token))

	session := Session{
		UserID:    userID,
		TokenHash: hex.EncodeToString(tokenHash[:]),
		UserAgent: userAgent,
		IPAddress: ipAddress,
		ExpiresAt: time.Now().Add(time.Hour * 24),
	}

	if err := s.repository.CreateSession(ctx, &session); err != nil {
		return Session{}, "", err
	}

	return session, token, nil
}
