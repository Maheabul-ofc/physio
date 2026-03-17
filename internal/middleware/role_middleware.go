package middleware

import (
	"net/http"

	"github.com/elvis902/physio-backend/internal/domain"
	"github.com/gin-gonic/gin"
)

// RequireRole is a composable middleware that must be used after AuthMiddleware.
// It checks the role of the already-loaded user and aborts with 403 if it doesn't match.
func RequireRole(role domain.Role) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, exists := c.Get(UserContextKey)
		if !exists {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}

		u, ok := user.(*domain.User)
		if !ok || u.Role != role {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "forbidden"})
			return
		}

		c.Next()
	}
}
