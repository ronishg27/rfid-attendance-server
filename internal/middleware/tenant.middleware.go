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
		var tenantSchema string
		if roleStr == string(public.SysAdmin) {
			tenantID = c.Query("orgId")
			log.Println("tenant id: ", tenantID) // debug log
			tenantSchema = c.Query("orgSchema")
			if tenantID == "" && tenantSchema == "" {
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
				c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid orgId"})
			} else {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid X-Tenant-ID"})
			}
			c.Abort()
			return
		}

		oq := queries.Public.Organization
		// Look up tenant schema
		// TODO: remove lookup through tenantSchema in the production
		// NOTE: OR on schema is TEMPORARY and ONLY for local testing.
		// MUST be removed before production.

		org, err := oq.WithContext(c).
			Where(oq.ID.Eq(tenantIDParsed)).Or(oq.Schema.Eq(tenantSchema)).
			First()
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "tenant not found"})
			c.Abort()
			return
		}

		// Create tenant query object
		tenantQ, tx, err := queries.Tenant(org.Schema)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to set tenant schema"})
			c.Abort()
			return
		}
		defer func() {
			if r := recover(); r != nil {
				tx.Rollback()
				panic(r)
			}
		}()

		defer tx.Rollback()
		// Inject into context
		c.Set("tenantQ", tenantQ)
		c.Set("tenantID", org.ID)
		c.Set("tenantSchema", org.Schema)
		log.Println(org.ID)

		c.Next()
		if c.IsAborted() || c.Writer.Status() >= 400 {
			return // deferred rollback will execute
		}

		if err := tx.Commit().Error; err != nil {
			log.Println("tx commit failed:", err)
		}
	}
}

/* in handlers

tenantQ := c.MustGet("tenantQ").(*db.TenantQueries)
tenantQ.Member.Create(&tenant.Member{...})

*/
