package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
)

type mockUsageRepo struct {
	dailyCounts map[domain.UsageEventType]int
}

func (m *mockUsageRepo) Record(_ context.Context, _ *domain.UsageEvent) error { return nil }
func (m *mockUsageRepo) CountToday(_ context.Context, _ string, et domain.UsageEventType) (int, error) {
	return m.dailyCounts[et], nil
}
func (m *mockUsageRepo) CountThisMonth(_ context.Context, _ string, et domain.UsageEventType) (int, error) {
	return m.dailyCounts[et], nil
}
func (m *mockUsageRepo) GetDailySummary(_ context.Context, _ string) (map[domain.UsageEventType]int, error) {
	return m.dailyCounts, nil
}

func TestQuotaBlocksAtLimit(t *testing.T) {
	gin.SetMode(gin.TestMode)

	repo := &mockUsageRepo{dailyCounts: map[domain.UsageEventType]int{
		domain.UsageAdventureAction: 25,
	}}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", "/api/turns", nil)
	c.Set("user", &domain.User{ID: "u1", Plan: "free"})

	handler := CheckQuota(repo, domain.UsageAdventureAction)
	handler(c)

	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429, got %d", w.Code)
	}

	var resp map[string]any
	json.Unmarshal(w.Body.Bytes(), &resp)
	if resp["upgrade"] != true {
		t.Error("expected upgrade=true in response")
	}
}

func TestQuotaAllowsBelowLimit(t *testing.T) {
	gin.SetMode(gin.TestMode)

	repo := &mockUsageRepo{dailyCounts: map[domain.UsageEventType]int{
		domain.UsageAdventureAction: 10,
	}}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", "/api/turns", nil)
	c.Set("user", &domain.User{ID: "u1", Plan: "free"})

	nextCalled := false
	c.Set("_handler", gin.HandlersChain{func(c *gin.Context) { nextCalled = true }})

	handler := CheckQuota(repo, domain.UsageAdventureAction)
	handler(c)

	if w.Code == http.StatusTooManyRequests {
		t.Fatal("should not be blocked when below limit")
	}
	_ = nextCalled
}

func TestQuotaDMInquirySeparate(t *testing.T) {
	gin.SetMode(gin.TestMode)

	repo := &mockUsageRepo{dailyCounts: map[domain.UsageEventType]int{
		domain.UsageAdventureAction: 25,
		domain.UsageDMInquiry:       10,
	}}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", "/api/dm-inquiries", nil)
	c.Set("user", &domain.User{ID: "u1", Plan: "free"})

	handler := CheckQuota(repo, domain.UsageDMInquiry)
	handler(c)

	if w.Code == http.StatusTooManyRequests {
		t.Fatal("DM inquiries should work even when adventure actions are exhausted")
	}
}

func TestQuotaPaidUserHigherLimits(t *testing.T) {
	gin.SetMode(gin.TestMode)

	repo := &mockUsageRepo{dailyCounts: map[domain.UsageEventType]int{
		domain.UsageAdventureAction: 30,
	}}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", "/api/turns", nil)
	c.Set("user", &domain.User{ID: "u1", Plan: "adventurer"})

	handler := CheckQuota(repo, domain.UsageAdventureAction)
	handler(c)

	if w.Code == http.StatusTooManyRequests {
		t.Fatal("adventurer has 100 actions/day, 30 should be allowed")
	}
}

func TestQuotaNearLimitSetsFlag(t *testing.T) {
	gin.SetMode(gin.TestMode)

	repo := &mockUsageRepo{dailyCounts: map[domain.UsageEventType]int{
		domain.UsageAdventureAction: 22,
	}}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", "/api/turns", nil)
	c.Set("user", &domain.User{ID: "u1", Plan: "free"})

	handler := CheckQuota(repo, domain.UsageAdventureAction)
	handler(c)

	if !IsNearLimit(c) {
		t.Error("22/25 should be near-limit (< 20% remaining)")
	}
}

func TestQuotaFriendlyMessage(t *testing.T) {
	gin.SetMode(gin.TestMode)

	repo := &mockUsageRepo{dailyCounts: map[domain.UsageEventType]int{
		domain.UsageAdventureAction: 25,
	}}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", "/api/turns", nil)
	c.Set("user", &domain.User{ID: "u1", Plan: "free"})

	handler := CheckQuota(repo, domain.UsageAdventureAction)
	handler(c)

	var resp map[string]any
	json.Unmarshal(w.Body.Bytes(), &resp)
	errMsg, ok := resp["error"].(string)
	if !ok {
		t.Fatal("expected error message")
	}
	if errMsg == "" {
		t.Error("error message should not be empty")
	}
	// Should not contain technical jargon
	for _, jargon := range []string{"token", "429", "rate_limit"} {
		if contains(errMsg, jargon) {
			t.Errorf("error message %q should not contain technical jargon %q", errMsg, jargon)
		}
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(s) > 0 && containsHelper(s, sub))
}

func containsHelper(s, sub string) bool {
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
