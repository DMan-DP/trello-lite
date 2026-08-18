package handler

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"trello-lite/internal/auth"
	"trello-lite/internal/domain"
)

type authServiceMock struct {
	user  *domain.User
	token string
	err   error
}

func (s *authServiceMock) Register(ctx context.Context, email, password string) (*domain.User, error) {
	return s.user, s.err
}

func (s *authServiceMock) Login(ctx context.Context, email, password string) (string, error) {
	return s.token, s.err
}

func TestRegister(t *testing.T) {
	t.Run("ok", func(t *testing.T) {
		body := bytes.NewBufferString(`{"email": "test@example.com", "password": "secret123"}`)
		req := httptest.NewRequest(http.MethodPost, "/auth/register", body)
		rec := httptest.NewRecorder()

		authServiceMock := &authServiceMock{user: &domain.User{ID: 1, Email: "test@example.com"}}
		authHandler := NewAuthHandler(authServiceMock)

		authHandler.Register(rec, req)

		if rec.Code != http.StatusCreated {
			t.Fatalf("got %d, want %d", rec.Code, http.StatusCreated)
		}
	})

	t.Run("email already exists", func(t *testing.T) {
		body := bytes.NewBufferString(`{"email": "test@example.com", "password": "secret123"}`)
		req := httptest.NewRequest(http.MethodPost, "/auth/register", body)
		rec := httptest.NewRecorder()

		authServiceMock := &authServiceMock{err: domain.ErrEmailAlreadyExists}
		authHandler := NewAuthHandler(authServiceMock)

		authHandler.Register(rec, req)

		if rec.Code != http.StatusConflict {
			t.Fatalf("got %d, want %d", rec.Code, http.StatusConflict)
		}
	})
}

func TestLogin(t *testing.T) {
	t.Run("ok", func(t *testing.T) {
		body := bytes.NewBufferString(`{"email": "test@example.com", "password": "secret123"}`)
		req := httptest.NewRequest(http.MethodPost, "/auth/login", body)
		rec := httptest.NewRecorder()

		authServiceMock := &authServiceMock{token: "fake-token"}
		authHandler := NewAuthHandler(authServiceMock)

		authHandler.Login(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("got %d, want %d", rec.Code, http.StatusOK)
		}
	})

	t.Run("unauthorized", func(t *testing.T) {
		body := bytes.NewBufferString(`{"email": "test@example.com", "password": "secret123"}`)
		req := httptest.NewRequest(http.MethodPost, "/auth/login", body)
		rec := httptest.NewRecorder()

		authServiceMock := &authServiceMock{err: auth.ErrInvalidCredentials}
		authHandler := NewAuthHandler(authServiceMock)

		authHandler.Login(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("got %d, want %d", rec.Code, http.StatusUnauthorized)
		}
	})
}

func TestMe(t *testing.T) {
	t.Run("ok", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/auth/me", nil)
		req = req.WithContext(auth.ContextWithUserID(req.Context(), 1))
		rec := httptest.NewRecorder()

		authHandler := NewAuthHandler(&authServiceMock{})

		authHandler.Me(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("got %d, want %d", rec.Code, http.StatusOK)
		}
	})

	t.Run("unauthorized", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/auth/me", nil)
		rec := httptest.NewRecorder()

		authHandler := NewAuthHandler(&authServiceMock{})

		authHandler.Me(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("got %d, want %d", rec.Code, http.StatusUnauthorized)
		}
	})
}
