package service

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/kleinspeedy/christmas-bingo/internal/models"
	"github.com/kleinspeedy/christmas-bingo/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

const (
	// SessionDuration is the lifetime of an authenticated session.
	SessionDuration = 3 * 24 * time.Hour
)

type session struct {
	user      models.User
	expiresAt time.Time
}

// SessionStore stores in-memory authenticated sessions.
type SessionStore struct {
	mu       sync.Mutex
	sessions map[string]session
}

// NewSessionStore creates an empty session store.
func NewSessionStore() *SessionStore {
	return &SessionStore{sessions: make(map[string]session)}
}

func (s *SessionStore) create(user models.User) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return "", fmt.Errorf("generate session token: %w", err)
	}

	token := hex.EncodeToString(tokenBytes)
	now := time.Now()
	s.removeExpiredLocked(now)
	s.sessions[token] = session{user: user, expiresAt: now.Add(SessionDuration)}

	return token, nil
}

// Authenticate returns the user associated with a valid session token.
func (s *SessionStore) Authenticate(token string) (models.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	s.removeExpiredLocked(now)
	value, ok := s.sessions[token]
	if !ok {
		return models.User{}, domainError(ErrorUnauthenticated, "Not authenticated")
	}
	return value.user, nil
}

// Delete removes a session token if it exists.
func (s *SessionStore) Delete(token string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.sessions, token)
}

func (s *SessionStore) removeExpiredLocked(now time.Time) {
	for token, value := range s.sessions {
		if !value.expiresAt.After(now) {
			delete(s.sessions, token)
		}
	}
}

// AuthService validates credentials and manages authentication sessions.
type AuthService struct {
	users    *repository.UserRepository
	sessions *SessionStore
}

// NewAuthService creates an authentication service.
func NewAuthService(users *repository.UserRepository, sessions *SessionStore) *AuthService {
	if sessions == nil {
		sessions = NewSessionStore()
	}
	return &AuthService{users: users, sessions: sessions}
}

// Register creates an account and returns its session token.
func (s *AuthService) Register(ctx context.Context, username, password string) (models.User, string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return models.User{}, "", internalError("Could not create account", "hash password", err)
	}

	user, created, err := s.users.Create(ctx, username, string(hash))
	if err != nil {
		return models.User{}, "", internalError("Could not create account", "create user", err)
	}

	if !created {
		return models.User{}, "", domainError(ErrorConflict, "Username is already taken")
	}
	token, err := s.sessions.create(user)
	if err != nil {
		return models.User{}, "", internalError("Could not create session", "create session", err)
	}

	return user, token, nil
}

// Login validates credentials and returns a new session token.
func (s *AuthService) Login(ctx context.Context, username, password string) (models.User, string, error) {
	user, passwordHash, err := s.users.FindByUsername(ctx, username)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(password)) != nil) {
		return models.User{}, "", domainError(ErrorUnauthenticated, "Invalid username or password")
	}
	if err != nil {
		return models.User{}, "", internalError("Could not log in", "find user for login", err)
	}

	token, err := s.sessions.create(user)
	if err != nil {
		return models.User{}, "", internalError("Could not create session", "create session", err)
	}

	return user, token, nil
}

// CurrentUser resolves a token to its authenticated user.
func (s *AuthService) CurrentUser(token string) (models.User, error) {
	return s.sessions.Authenticate(token)
}

// Logout invalidates the supplied session token.
func (s *AuthService) Logout(token string) {
	if token != "" {
		s.sessions.Delete(token)
	}
}
