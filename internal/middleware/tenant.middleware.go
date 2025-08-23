package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/ronishg27/rfid_attendance/config"
	"github.com/ronishg27/rfid_attendance/internal/db"
	"github.com/ronishg27/rfid_attendance/internal/models/public"
)

// TenantMiddleware injects tenant-specific queries into context
func TenantMiddleware(queries *db.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		adminRole, _ := c.Get("role")
		tenantID := c.GetHeader("X-Tenant-ID")

		if adminRole == public.SysAdmin {
			c.Set("admin", true)
			c.Next()
			return
		}

		if tenantID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "X-Tenant-ID header required"})
			c.Abort()
			return
		}

		tenantIDParsed, err := uuid.Parse(tenantID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid X-Tenant-ID"})
			c.Abort()
			return
		}
		// tenantID = tenantIDParsed.String()

		// Look up tenant schema
		org, err := queries.Public.Organization.WithContext(c).
			Where(queries.Public.Organization.ID.Eq(tenantIDParsed)).
			First()
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "tenant not found"})
			c.Abort()
			return
		}

		// Create tenant query object
		tenantQ, err := queries.Tenant(config.DB, org.Schema)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to set tenant schema"})
			c.Abort()
			return
		}

		// Inject into context
		c.Set("tenantQ", tenantQ)
		c.Set("tenantSchema", org.Schema)

		c.Next()
	}
}

/* in handlers

tenantQ := c.MustGet("tenantQ").(*db.TenantQueries)
tenantQ.Member.Create(&tenant.Member{...})


*/
