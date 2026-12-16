package web

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandlerServesSPAForClientRoutes(t *testing.T) {
	api := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusAccepted)
	})
	handler, err := Handler(api)
	if err != nil {
		t.Fatal(err)
	}

	for _, route := range []string{"/", "/login", "/register", "/dashboard", "/unknown/client/route"} {
		t.Run(route, func(t *testing.T) {
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, route, nil))
			if response.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d, location = %q", response.Code, http.StatusOK, response.Header().Get("Location"))
			}
		})
	}
}

func TestHandlerDoesNotFallbackForAPIRoutes(t *testing.T) {
	api := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusAccepted)
	})
	handler, err := Handler(api)
	if err != nil {
		t.Fatal(err)
	}

	for _, route := range []string{"/api/unknown", "/docs"} {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, route, nil))
		if response.Code != http.StatusAccepted {
			t.Errorf("%s status = %d, want %d", route, response.Code, http.StatusAccepted)
		}
	}
}
