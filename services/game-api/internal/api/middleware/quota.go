package middleware

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/repository"
)

func CheckQuota(usageRepo repository.UsageRepo, eventType domain.UsageEventType) gin.HandlerFunc {
	return func(c *gin.Context) {
		user := GetUser(c)
		if user == nil {
			c.Next()
			return
		}

		limits := domain.GetPlanLimits(user.Plan)
		var limit int
		switch eventType {
		case domain.UsageAdventureAction:
			limit = limits.AdventureActionsDay
		case domain.UsageDMInquiry:
			limit = limits.DMInquiriesDay
		case domain.UsageBuilderCredit:
			limit = limits.BuilderCreditsMonth
		default:
			c.Next()
			return
		}

		var count int
		var err error
		if eventType == domain.UsageBuilderCredit {
			count, err = usageRepo.CountThisMonth(c.Request.Context(), user.ID, eventType)
		} else {
			count, err = usageRepo.CountToday(c.Request.Context(), user.ID, eventType)
		}
		if err != nil {
			c.Next()
			return
		}

		if count >= limit {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error":   fmt.Sprintf("You've reached today's limit of %d %s on the %s plan.", limit, quotaLabel(eventType), user.Plan),
				"upgrade": true,
			})
			c.Abort()
			return
		}

		remaining := limit - count
		c.Set("quota_remaining", remaining)
		if float64(remaining)/float64(limit) < 0.2 {
			c.Set("quota_near_limit", true)
		}

		c.Next()
	}
}

func GetQuotaRemaining(c *gin.Context) (int, bool) {
	v, exists := c.Get("quota_remaining")
	if !exists {
		return 0, false
	}
	return v.(int), true
}

func IsNearLimit(c *gin.Context) bool {
	v, exists := c.Get("quota_near_limit")
	if !exists {
		return false
	}
	return v.(bool)
}

func quotaLabel(t domain.UsageEventType) string {
	switch t {
	case domain.UsageAdventureAction:
		return "adventure actions"
	case domain.UsageDMInquiry:
		return "questions to the DM"
	case domain.UsageBuilderCredit:
		return "builder credits"
	default:
		return string(t)
	}
}
