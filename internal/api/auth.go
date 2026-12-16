package api

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"golang.org/x/crypto/bcrypt"
)

const (
	sessionCookieName = "christmas_bingo_session"
	sessionDuration   = 3 * 24 * time.Hour
)

type credentialsInput struct {
	Body struct {
		Username string `json:"username" minLength:"3" maxLength:"32" doc:"Username (no email required)"`
		Password string `json:"password" minLength:"8" maxLength:"72" doc:"Password"`
	}
	ForwardedProto string `header:"X-Forwarded-Proto"`
}

type userBody struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
}

type userOutput struct {
	SetCookie    *http.Cookie `header:"Set-Cookie"`
	CacheControl string       `header:"Cache-Control"`
	Body         userBody
}

type cookieInput struct {
	Cookie         string `header:"Cookie"`
	ForwardedProto string `header:"X-Forwarded-Proto"`
}

type logoutOutput struct {
	SetCookie    *http.Cookie `header:"Set-Cookie"`
	CacheControl string       `header:"Cache-Control"`
}

type authService struct {
	database *sql.DB
	sessions *sessionStore
}

type session struct {
	userID    int64
	username  string
	expiresAt time.Time
}

type sessionStore struct {
	mu       sync.Mutex
	sessions map[string]session
}

func newSessionStore() *sessionStore {
	return &sessionStore{sessions: make(map[string]session)}
}

func (s *sessionStore) create(userID int64, username string) (string, error) {
	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return "", err
	}
	token := hex.EncodeToString(tokenBytes)

	s.mu.Lock()
	defer s.mu.Unlock()
	s.removeExpiredLocked(time.Now())
	s.sessions[token] = session{
		userID:    userID,
		username:  username,
		expiresAt: time.Now().Add(sessionDuration),
	}
	return token, nil
}

func (s *sessionStore) get(token string) (session, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	s.removeExpiredLocked(now)
	value, ok := s.sessions[token]
	return value, ok
}

func (s *sessionStore) delete(token string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.sessions, token)
}

func (s *sessionStore) removeExpiredLocked(now time.Time) {
	for token, value := range s.sessions {
		if !value.expiresAt.After(now) {
			delete(s.sessions, token)
		}
	}
}

func RegisterAuthRoutes(api huma.API, database *sql.DB) {
	service := &authService{
		database: database,
		sessions: newSessionStore(),
	}

	huma.Register(api, huma.Operation{
		OperationID:   "register",
		Method:        http.MethodPost,
		Path:          "/api/auth/register",
		Summary:       "Create an account",
		Tags:          []string{"Authentication"},
		DefaultStatus: http.StatusCreated,
		Errors:        []int{http.StatusBadRequest, http.StatusConflict, http.StatusInternalServerError},
	}, service.register)

	huma.Register(api, huma.Operation{
		OperationID: "login",
		Method:      http.MethodPost,
		Path:        "/api/auth/login",
		Summary:     "Log in",
		Tags:        []string{"Authentication"},
		Errors:      []int{http.StatusUnauthorized, http.StatusInternalServerError},
	}, service.login)

	huma.Register(api, huma.Operation{
		OperationID: "logout",
		Method:      http.MethodPost,
		Path:        "/api/auth/logout",
		Summary:     "Log out",
		Tags:        []string{"Authentication"},
	}, service.logout)

	huma.Register(api, huma.Operation{
		OperationID: "getCurrentUser",
		Method:      http.MethodGet,
		Path:        "/api/auth/me",
		Summary:     "Get the current user",
		Tags:        []string{"Authentication"},
		Errors:      []int{http.StatusUnauthorized},
	}, service.currentUser)
}

func (s *authService) register(_ context.Context, input *credentialsInput) (*userOutput, error) {
	username := strings.TrimSpace(input.Body.Username)
	if len(username) < 3 || len(username) > 32 {
		return nil, huma.NewError(http.StatusBadRequest, "Username must be between 3 and 32 characters")
	}
	if len(input.Body.Password) < 8 || len(input.Body.Password) > 72 {
		return nil, huma.NewError(http.StatusBadRequest, "Password must be between 8 and 72 characters")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(input.Body.Password), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("hash password: %v", err)
		return nil, huma.NewError(http.StatusInternalServerError, "Could not create account")
	}

	result, err := s.database.Exec(
		"INSERT INTO users (username, password_hash) VALUES (?, ?) ON CONFLICT(username) DO NOTHING",
		username,
		string(hash),
	)
	if err != nil {
		log.Printf("insert user: %v", err)
		return nil, huma.NewError(http.StatusInternalServerError, "Could not create account")
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		log.Printf("read inserted user result: %v", err)
		return nil, huma.NewError(http.StatusInternalServerError, "Could not create account")
	}

	if rowsAffected == 0 {
		return nil, huma.NewError(http.StatusConflict, "Username is already taken")
	}

	var user userBody
	if err := s.database.QueryRow(
		"SELECT id, username FROM users WHERE username = ?",
		username,
	).Scan(&user.ID, &user.Username); err != nil {
		log.Printf("read created user: %v", err)
		return nil, huma.NewError(http.StatusInternalServerError, "Could not create account")
	}

	cookie, err := s.createSessionCookie(user, input.ForwardedProto)
	if err != nil {
		return nil, err
	}
	return &userOutput{SetCookie: &cookie, CacheControl: "no-store", Body: user}, nil
}

func (s *authService) login(_ context.Context, input *credentialsInput) (*userOutput, error) {
	var user userBody
	var passwordHash string

	err := s.database.QueryRow(
		"SELECT id, username, password_hash FROM users WHERE username = ?",
		strings.TrimSpace(input.Body.Username),
	).Scan(&user.ID, &user.Username, &passwordHash)

	if errors.Is(err, sql.ErrNoRows) || (err == nil && bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(input.Body.Password)) != nil) {
		return nil, huma.NewError(http.StatusUnauthorized, "Invalid username or password")
	}

	if err != nil {
		log.Printf("find user for login: %v", err)
		return nil, huma.NewError(http.StatusInternalServerError, "Could not log in")
	}

	cookie, err := s.createSessionCookie(user, input.ForwardedProto)
	if err != nil {
		return nil, err
	}
	return &userOutput{SetCookie: &cookie, CacheControl: "no-store", Body: user}, nil
}

func (s *authService) logout(_ context.Context, input *cookieInput) (*logoutOutput, error) {
	if token := sessionToken(input.Cookie); token != "" {
		s.sessions.delete(token)
	}

	return &logoutOutput{
		SetCookie: &http.Cookie{
			Name:     sessionCookieName,
			Value:    "",
			Path:     "/",
			MaxAge:   -1,
			HttpOnly: true,
			Secure:   secureCookie(input.ForwardedProto),
			SameSite: http.SameSiteLaxMode,
		},
		CacheControl: "no-store",
	}, nil
}

func (s *authService) currentUser(_ context.Context, input *cookieInput) (*userOutput, error) {
	token := sessionToken(input.Cookie)
	if token == "" {
		return nil, huma.NewError(http.StatusUnauthorized, "Not authenticated")
	}

	value, ok := s.sessions.get(token)
	if !ok {
		return nil, huma.NewError(http.StatusUnauthorized, "Not authenticated")
	}

	return &userOutput{
		CacheControl: "no-store",
		Body:         userBody{ID: value.userID, Username: value.username},
	}, nil
}

func (s *authService) createSessionCookie(user userBody, forwardedProto string) (http.Cookie, error) {
	token, err := s.sessions.create(user.ID, user.Username)
	if err != nil {
		log.Printf("create session: %v", err)
		return http.Cookie{}, huma.NewError(http.StatusInternalServerError, "Could not create session")
	}
	return http.Cookie{
		Name:     sessionCookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   int(sessionDuration.Seconds()),
		HttpOnly: true,
		Secure:   secureCookie(forwardedProto),
		SameSite: http.SameSiteLaxMode,
	}, nil
}

func secureCookie(forwardedProto string) bool {
	return strings.EqualFold(forwardedProto, "https") || strings.EqualFold(os.Getenv("COOKIE_SECURE"), "true")
}

func sessionToken(cookieHeader string) string {
	request := &http.Request{Header: http.Header{"Cookie": []string{cookieHeader}}}
	cookie, err := request.Cookie(sessionCookieName)

	if err != nil {
		return ""
	}
	return cookie.Value
}
