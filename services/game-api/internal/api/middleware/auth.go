package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/repository"
)

func RequireAuth(sessions repository.SessionRepo, users repository.UserRepo) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !extractAuth(c, sessions, users) {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
			return
		}
		c.Next()
	}
}

func OptionalAuth(sessions repository.SessionRepo, users repository.UserRepo) gin.HandlerFunc {
	return func(c *gin.Context) {
		extractAuth(c, sessions, users)
		c.Next()
	}
}

func extractAuth(c *gin.Context, sessions repository.SessionRepo, users repository.UserRepo) bool {
	header := c.GetHeader("Authorization")
	if header == "" {
		return false
	}
	token := strings.TrimPrefix(header, "Bearer ")
	if token == header {
		return false
	}

	session, err := sessions.GetByToken(c.Request.Context(), token)
	if err != nil {
		return false
	}

	user, err := users.GetByID(c.Request.Context(), session.UserID)
	if err != nil {
		return false
	}

	c.Set("session", session)
	c.Set("user", user)
	return true
}

func GetUser(c *gin.Context) *domain.User {
	user, exists := c.Get("user")
	if !exists {
		return nil
	}
	u, ok := user.(*domain.User)
	if !ok {
		return nil
	}
	return u
}
