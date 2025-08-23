package middleware

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/ronishg27/rfid_attendance/internal/models/public"
)

func SuperAdminMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Check if the user is a super admin
		role, exists := c.Get("role")
		log.Println("User role:", role)
		if !exists || role != string(public.SysAdmin) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Forbidden: System admin access required"})
			return
		}
		c.Next()
	}
}
