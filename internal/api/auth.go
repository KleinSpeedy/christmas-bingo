package api

import (
	"context"
	"net/http"
	"os"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/kleinspeedy/christmas-bingo/internal/models"
	"github.com/kleinspeedy/christmas-bingo/internal/service"
)

const sessionCookieName = "christmas_bingo_session"

type credentialsInput struct {
	Body struct {
		Username string `json:"username" doc:"Username (no email required)"`
		Password string `json:"password" doc:"Password"`
	}
	ForwardedProto string `header:"X-Forwarded-Proto"`
}

type userOutput struct {
	SetCookie    *http.Cookie `header:"Set-Cookie"`
	CacheControl string       `header:"Cache-Control"`
	Body         models.User
}

type cookieInput struct {
	Cookie         string `header:"Cookie"`
	ForwardedProto string `header:"X-Forwarded-Proto"`
}

type logoutOutput struct {
	SetCookie    *http.Cookie `header:"Set-Cookie"`
	CacheControl string       `header:"Cache-Control"`
}

type authHandler struct {
	service *service.AuthService
}

// RegisterAuthRoutes registers authentication endpoints and returns their session store.
func RegisterAuthRoutes(api huma.API, auth *service.AuthService) {
	handler := &authHandler{service: auth}
	huma.Register(api, huma.Operation{
		OperationID: "register", Method: http.MethodPost, Path: "/api/auth/register",
		Summary: "Create an account", Tags: []string{"Authentication"},
		DefaultStatus: http.StatusCreated,
		Errors:        []int{http.StatusBadRequest, http.StatusConflict, http.StatusInternalServerError},
	}, handler.register)

	huma.Register(api, huma.Operation{
		OperationID: "login", Method: http.MethodPost, Path: "/api/auth/login",
		Summary: "Log in", Tags: []string{"Authentication"},
		Errors: []int{http.StatusBadRequest, http.StatusUnauthorized, http.StatusInternalServerError},
	}, handler.login)

	huma.Register(api, huma.Operation{
		OperationID: "logout", Method: http.MethodPost, Path: "/api/auth/logout",
		Summary: "Log out", Tags: []string{"Authentication"},
	}, handler.logout)

	huma.Register(api, huma.Operation{
		OperationID: "getCurrentUser", Method: http.MethodGet, Path: "/api/auth/me",
		Summary: "Get the current user", Tags: []string{"Authentication"},
		Errors: []int{http.StatusUnauthorized},
	}, handler.currentUser)
}

func (h *authHandler) register(ctx context.Context, input *credentialsInput) (*userOutput, error) {
	username, err := validateCredentials(input)
	if err != nil {
		return nil, err
	}

	user, token, err := h.service.Register(ctx, username, input.Body.Password)
	if err != nil {
		return nil, mapServiceError(err)
	}

	cookie := sessionCookie(token, input.ForwardedProto)
	return &userOutput{SetCookie: &cookie, CacheControl: "no-store", Body: user}, nil
}

func (h *authHandler) login(ctx context.Context, input *credentialsInput) (*userOutput, error) {
	username, err := validateCredentials(input)
	if err != nil {
		return nil, err
	}

	user, token, err := h.service.Login(ctx, username, input.Body.Password)
	if err != nil {
		return nil, mapServiceError(err)
	}

	cookie := sessionCookie(token, input.ForwardedProto)
	return &userOutput{SetCookie: &cookie, CacheControl: "no-store", Body: user}, nil
}

func validateCredentials(input *credentialsInput) (string, error) {
	username := strings.TrimSpace(input.Body.Username)
	if len(username) < 3 || len(username) > 32 {
		return "", huma.NewError(http.StatusBadRequest, "Username must be between 3 and 32 characters")
	}
	if len(input.Body.Password) < 8 || len(input.Body.Password) > 72 {
		return "", huma.NewError(http.StatusBadRequest, "Password must be between 8 and 72 characters")
	}
	return username, nil
}

func (h *authHandler) logout(_ context.Context, input *cookieInput) (*logoutOutput, error) {
	h.service.Logout(sessionToken(input.Cookie))
	return &logoutOutput{
		SetCookie: &http.Cookie{
			Name: sessionCookieName, Value: "", Path: "/", MaxAge: -1,
			HttpOnly: true, Secure: secureCookie(input.ForwardedProto), SameSite: http.SameSiteLaxMode,
		},
		CacheControl: "no-store",
	}, nil
}

func (h *authHandler) currentUser(_ context.Context, input *cookieInput) (*userOutput, error) {
	user, err := h.service.CurrentUser(sessionToken(input.Cookie))
	if err != nil {
		return nil, mapServiceError(err)
	}

	return &userOutput{CacheControl: "no-store", Body: user}, nil
}

func sessionCookie(token, forwardedProto string) http.Cookie {
	return http.Cookie{
		Name: sessionCookieName, Value: token, Path: "/", MaxAge: int(service.SessionDuration.Seconds()),
		HttpOnly: true, Secure: secureCookie(forwardedProto), SameSite: http.SameSiteLaxMode,
	}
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
