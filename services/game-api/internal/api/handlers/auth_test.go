package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
)

type mockUserRepo struct {
	users map[string]*domain.User
}

func newMockUserRepo() *mockUserRepo {
	return &mockUserRepo{users: make(map[string]*domain.User)}
}

func (m *mockUserRepo) Create(_ context.Context, u *domain.User) error {
	for _, existing := range m.users {
		if existing.Email == u.Email {
			return fmt.Errorf("duplicate email")
		}
	}
	u.ID = fmt.Sprintf("user_%d", len(m.users)+1)
	u.CreatedAt = time.Now()
	u.UpdatedAt = time.Now()
	m.users[u.ID] = u
	return nil
}

func (m *mockUserRepo) GetByID(_ context.Context, id string) (*domain.User, error) {
	u, ok := m.users[id]
	if !ok {
		return nil, fmt.Errorf("not found")
	}
	return u, nil
}

func (m *mockUserRepo) GetByEmail(_ context.Context, email string) (*domain.User, error) {
	for _, u := range m.users {
		if u.Email == email {
			return u, nil
		}
	}
	return nil, fmt.Errorf("not found")
}

func (m *mockUserRepo) UpdatePlan(_ context.Context, id, plan string) error {
	u, ok := m.users[id]
	if !ok {
		return fmt.Errorf("not found")
	}
	u.Plan = plan
	return nil
}

type mockSessionRepo struct {
	sessions map[string]*domain.Session
}

func newMockSessionRepo() *mockSessionRepo {
	return &mockSessionRepo{sessions: make(map[string]*domain.Session)}
}

func (m *mockSessionRepo) Create(_ context.Context, s *domain.Session) error {
	s.ID = fmt.Sprintf("sess_%d", len(m.sessions)+1)
	s.CreatedAt = time.Now()
	m.sessions[s.Token] = s
	return nil
}

func (m *mockSessionRepo) GetByToken(_ context.Context, token string) (*domain.Session, error) {
	s, ok := m.sessions[token]
	if !ok {
		return nil, fmt.Errorf("not found")
	}
	if s.ExpiresAt.Before(time.Now()) {
		return nil, fmt.Errorf("expired")
	}
	return s, nil
}

func (m *mockSessionRepo) Delete(_ context.Context, id string) error {
	for token, s := range m.sessions {
		if s.ID == id {
			delete(m.sessions, token)
			return nil
		}
	}
	return nil
}

func (m *mockSessionRepo) DeleteExpired(_ context.Context) error {
	for token, s := range m.sessions {
		if s.ExpiresAt.Before(time.Now()) {
			delete(m.sessions, token)
		}
	}
	return nil
}

func setupAuthRouter() (*gin.Engine, *AuthHandler, *mockUserRepo, *mockSessionRepo) {
	gin.SetMode(gin.TestMode)
	users := newMockUserRepo()
	sessions := newMockSessionRepo()
	h := NewAuthHandler(users, sessions)

	r := gin.New()
	r.POST("/api/auth/register", h.Register)
	r.POST("/api/auth/login", h.Login)
	return r, h, users, sessions
}

func TestRegisterCreatesUser(t *testing.T) {
	r, _, users, sessions := setupAuthRouter()

	body, _ := json.Marshal(map[string]string{
		"email":       "test@example.com",
		"displayName": "Tester",
		"password":    "securepassword123",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/auth/register", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201. Body: %s", w.Code, w.Body.String())
	}

	var resp map[string]any
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp["token"] == nil || resp["token"] == "" {
		t.Error("expected token in response")
	}
	if len(users.users) != 1 {
		t.Errorf("expected 1 user, got %d", len(users.users))
	}
	if len(sessions.sessions) != 1 {
		t.Errorf("expected 1 session, got %d", len(sessions.sessions))
	}
}

func TestLoginWithCorrectPassword(t *testing.T) {
	r, _, _, _ := setupAuthRouter()

	// Register
	body, _ := json.Marshal(map[string]string{
		"email": "test@example.com", "displayName": "Tester", "password": "securepassword123",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/auth/register", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	// Login
	body, _ = json.Marshal(map[string]string{
		"email": "test@example.com", "password": "securepassword123",
	})
	req = httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200. Body: %s", w.Code, w.Body.String())
	}

	var resp map[string]any
	json.Unmarshal(w.Body.Bytes(), &resp)
	if resp["token"] == nil || resp["token"] == "" {
		t.Error("expected token in login response")
	}
}

func TestLoginWithWrongPassword(t *testing.T) {
	r, _, _, _ := setupAuthRouter()

	// Register
	body, _ := json.Marshal(map[string]string{
		"email": "test@example.com", "displayName": "Tester", "password": "securepassword123",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/auth/register", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	// Login with wrong password
	body, _ = json.Marshal(map[string]string{
		"email": "test@example.com", "password": "wrongpassword",
	})
	req = httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", w.Code)
	}
}

func TestRegisterDuplicateEmail(t *testing.T) {
	r, _, _, _ := setupAuthRouter()

	body, _ := json.Marshal(map[string]string{
		"email": "test@example.com", "displayName": "Tester", "password": "securepassword123",
	})

	// First registration
	req := httptest.NewRequest(http.MethodPost, "/api/auth/register", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("first register: status = %d", w.Code)
	}

	// Duplicate
	body, _ = json.Marshal(map[string]string{
		"email": "test@example.com", "displayName": "Tester2", "password": "anotherpassword1",
	})
	req = httptest.NewRequest(http.MethodPost, "/api/auth/register", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusConflict {
		t.Fatalf("duplicate register: status = %d, want 409", w.Code)
	}
}
