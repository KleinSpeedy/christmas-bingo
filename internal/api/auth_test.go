package api

import (
	"net/http"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"github.com/kleinspeedy/christmas-bingo/internal/db"
	"github.com/kleinspeedy/christmas-bingo/internal/repository"
	"github.com/kleinspeedy/christmas-bingo/internal/service"
)

func TestAuthenticationEndpoints(t *testing.T) {
	database, err := db.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		if err := database.Close(); err != nil {
			t.Errorf("close test database: %v", err)
		}
	})
	mux := http.NewServeMux()
	api := humago.New(mux, huma.DefaultConfig("Test API", "1.0.0"))
	auth := service.NewAuthService(repository.NewUserRepository(database), nil)
	RegisterAuthRoutes(api, auth)

	for _, body := range []string{
		`{"username":"  ab  ","password":"password123"}`,
		`{"username":"authuser","password":"short"}`,
	} {
		response := requestJSON(t, mux, http.MethodPost, "/api/auth/register", "", body)
		if response.Code != http.StatusBadRequest {
			t.Fatalf("invalid registration status = %d, want %d", response.Code, http.StatusBadRequest)
		}
	}

	response := requestJSON(t, mux, http.MethodPost, "/api/auth/register", "", `{"username":"  authuser  ","password":"password123"}`)
	if response.Code != http.StatusCreated {
		t.Fatalf("register status = %d, body = %s", response.Code, response.Body.String())
	}
	cookies := response.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != sessionCookieName || !cookies[0].HttpOnly {
		t.Fatalf("register returned unexpected session cookie: %+v", cookies)
	}
	token := cookies[0].Value

	response = requestJSON(t, mux, http.MethodGet, "/api/auth/me", token, "")
	if response.Code != http.StatusOK {
		t.Fatalf("current user status = %d, body = %s", response.Code, response.Body.String())
	}

	response = requestJSON(t, mux, http.MethodPost, "/api/auth/register", "", `{"username":"authuser","password":"password123"}`)
	if response.Code != http.StatusConflict {
		t.Fatalf("duplicate registration status = %d, want %d", response.Code, http.StatusConflict)
	}

	response = requestJSON(t, mux, http.MethodPost, "/api/auth/login", "", `{"username":" authuser ","password":"password123"}`)
	if response.Code != http.StatusOK {
		t.Fatalf("login status = %d, body = %s", response.Code, response.Body.String())
	}

	response = requestJSON(t, mux, http.MethodPost, "/api/auth/logout", token, "")
	if response.Code != http.StatusOK && response.Code != http.StatusNoContent {
		t.Fatalf("logout status = %d, body = %s", response.Code, response.Body.String())
	}
	response = requestJSON(t, mux, http.MethodGet, "/api/auth/me", token, "")
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("current user after logout status = %d, want %d", response.Code, http.StatusUnauthorized)
	}
}
