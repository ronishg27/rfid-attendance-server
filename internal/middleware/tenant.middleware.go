package middleware

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/ronishg27/rfid_attendance/internal/db"
	"github.com/ronishg27/rfid_attendance/internal/models/public"
)

// TenantMiddleware injects tenant-specific queries into context
func TenantMiddleware(queries *db.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {

		adminRole, _ := c.Get("role")
		roleStr, ok := adminRole.(string)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid role type"})
			c.Abort()
			return
		}
		// tenantID := c.GetHeader("X-Tenant-ID")
		var tenantID string

		if roleStr == string(public.SysAdmin) {
			tenantID = c.Query("orgId")
			log.Println(tenantID)
			if tenantID == "" {
				c.JSON(http.StatusBadRequest, gin.H{"error": "orgId query parameter is required for system admin"})
				c.Abort()
				return
			}
		} else {
			tenantID = c.GetHeader("X-Tenant-ID")
			if tenantID == "" {
				c.JSON(http.StatusBadRequest, gin.H{"error": "X-Tenant-ID header required"})
				c.Abort()
				return
			}
		}

		// if tenantID == "" {
		// 	// check if the user is admin
		// 	if adminRole == string(public.SysAdmin) {
		// 		c.Set(string(public.SysAdmin), true)

		// 	} else {
		// 		c.JSON(http.StatusBadRequest, gin.H{"error": "X-Tenant-ID header required"})
		// 		c.Abort()
		// 		return
		// 	}
		// }

		tenantIDParsed, err := uuid.Parse(tenantID)
		if err != nil {
			if roleStr == string(public.SysAdmin) {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid org_id"})
			} else {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid X-Tenant-ID"})
			}
			c.Abort()
			return
		}

		oq := queries.Public.Organization
		// Look up tenant schema
		org, err := oq.WithContext(c).
			Where(oq.ID.Eq(tenantIDParsed)).
			First()
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "tenant not found"})
			c.Abort()
			return
		}

		// Create tenant query object
		tenantQ, err := queries.Tenant(queries.DB, org.Schema)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to set tenant schema"})
			c.Abort()
			return
		}

		// Inject into context
		c.Set("tenantQ", tenantQ)
		c.Set("tenantID", org.ID)
		c.Set("tenantSchema", org.Schema)
		log.Println(org.ID)

		c.Next()
	}
}

/* in handlers

tenantQ := c.MustGet("tenantQ").(*db.TenantQueries)
tenantQ.Member.Create(&tenant.Member{...})


*/
