package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Example handler
func SomeAuthHandler(c *gin.Context) {
	// ... your code here ...
	c.JSON(http.StatusOK, gin.H{"message": "auth handler"})
} // <-- Make sure this closing brace exists for every function
