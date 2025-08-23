package utils

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/ronishg27/rfid_attendance/internal/models/public"
)

func IsSystemAdmin(c *gin.Context) bool {
	_, _, role := GetAuthContext(c)

	if role != string(public.SysAdmin) {
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
		return false
	}
	return true
}

func IsOrgAdmin(c *gin.Context) bool {
	_, _, role := GetAuthContext(c)

	if role != string(public.OrgAdmin) {
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
		return false
	}
	return true
}
