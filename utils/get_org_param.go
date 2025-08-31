package utils

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func GetOrgParam(c *gin.Context) uuid.UUID {
	orgIDParam := c.Param("org_id")
	if orgIDParam == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Organization ID is required"})
		c.Abort()
		return uuid.Nil
	}
	orgID, err := uuid.Parse(orgIDParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid organization ID"})
		c.Abort()
		return uuid.Nil
	}
	return orgID

}
