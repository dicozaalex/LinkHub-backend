package middleware

import (
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/supabase-community/gotrue-go"
)

var supabaseClient = gotrue.New(
	os.Getenv("SUPABASE_URL"),
	os.Getenv("SUPABASE_SERVICE_KEY"),
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Authorization header required"})
			return
		}

		token := strings.TrimPrefix(authHeader, "Bearer ")

		// This call returns a *types.UserResponse, error
		userResponse, err := supabaseClient.WithToken(token).GetUser()
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			return
		}

		// Add the entire user response object to the context
		c.Set("user", userResponse)
		c.Next()
	}
}
