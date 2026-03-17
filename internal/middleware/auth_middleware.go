package middleware

import (
	"context"
	"net/http"

	"github.com/elvis902/physio-backend/internal/infrastructure/firebase"
	"github.com/elvis902/physio-backend/internal/repository"
	"github.com/gin-gonic/gin"
)

const UserContextKey = "user"

func AuthMiddleware(userRepo repository.UserRepository) gin.HandlerFunc {

	return func(c *gin.Context) {

		tokenString, err := c.Cookie("session")
		if err != nil || tokenString == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "missing session cookie",
			})
			return
		}

		ctx := context.Background()

		// Verify Firebase token
		token, err := firebase.AuthClient.VerifyIDToken(ctx, tokenString)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "invalid or expired session",
			})
			return
		}

		uid := token.UID

		// Load internal user
		user, err := userRepo.GetByFirebaseUID(ctx, uid)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "user not registered",
			})
			return
		}

		// Attach user to context
		c.Set(UserContextKey, user)

		c.Next()
	}
}
