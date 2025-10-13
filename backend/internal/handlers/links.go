package handlers

import (
	"context"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/supabase-community/gotrue-go/types"
)

type Link struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	URL   string `json:"url"`
}

func GetLinks(c *gin.Context) {
	userValue, exists := c.Get("user")
	if !exists {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "User not found in context"})
		return
	}
	user, ok := userValue.(*types.UserResponse)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid user type in context"})
		return
	}
	userID := user.User.ID

	var links []Link
	rows, err := DB.Query(context.Background(), "SELECT id, title, url FROM links WHERE user_id = $1 ORDER BY position", userID)
	if err != nil {
		log.Printf("Query error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch links"})
		return
	}
	defer rows.Close()

	for rows.Next() {
		var link Link
		if err := rows.Scan(&link.ID, &link.Title, &link.URL); err != nil {
			log.Printf("Scan error: %v", err)
			continue
		}
		links = append(links, link)
	}

	c.JSON(http.StatusOK, links)
}
