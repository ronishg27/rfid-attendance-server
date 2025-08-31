package utils

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func GetAuthContext(c *gin.Context) (userID, email, role string) {
	uid, _ := c.Get("user_id")
	em, _ := c.Get("email")
	rl, _ := c.Get("role")
	return uid.(string), em.(string), rl.(string)
}

func GetUserID(c *gin.Context) string {
	if userID, ok := c.Get("user_id"); ok {
		if idStr, ok := userID.(string); ok {
			return idStr
		}
	}
	c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized Request"})
	return ""
}

func GetUserUuid(c *gin.Context) uuid.UUID {
	if userID, ok := c.Get("user_id"); ok {
		log.Println(userID)
		if id, err := uuid.Parse(userID.(string)); err == nil {
			log.Println(id)
			return id
		}
	}
	// c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized Request"})
	return uuid.Nil
}
