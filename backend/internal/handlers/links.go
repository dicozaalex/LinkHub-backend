package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/supabase-community/gotrue-go/types"
)

func GetLinks(c *gin.Context) {
	// Retrieve the user from the context
	userValue, exists := c.Get("user")
	if !exists {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "User not found in context"})
		return
	}

	// FIX: Type assert directly to *gotrue.User
	user, ok := userValue.(*types.UserResponse)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid user type in context"})
		return
	}

	// Now you can access the user's ID directly
	userID := user.ID

	c.JSON(http.StatusOK, gin.H{
		"message": "This would be a list of links for user",
		"userID":  userID,
	})
}
