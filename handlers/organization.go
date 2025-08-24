package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/ronishg27/rfid_attendance/config"
	"github.com/ronishg27/rfid_attendance/internal/db"
	"github.com/ronishg27/rfid_attendance/internal/models/public"
	"github.com/ronishg27/rfid_attendance/utils"
)

type OrgReq struct {
	Name  string `json:"name" binding:"required"`
	Email string `json:"email" binding:"required,email"`
}

// system admin endpoint
func RegisterOrganizationHandler(c *gin.Context) {

	// queries := c.MustGet("queries").(*db.Queries)

	var req OrgReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// userId, err := c.Get("user_id")
	// if !err {
	// 	c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
	// 	return
	// }
	// userIdUuid := userId.(uuid.UUID)

	userId := utils.GetUserUuid(c)
	if userId == uuid.Nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	org := &public.Organization{
		Name:        req.Name,
		Email:       req.Email,
		Schema:      utils.GetTenantName(req.Name),
		CreatedById: &userId,
	}

	// ✅ Delegate schema creation + migration to ProvisionTenant
	if err := db.ProvisionTenant(config.DB, org, c); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// later you can use tenantQ.Member.WithContext(c).Create(&tenant.Member{...})
	c.JSON(http.StatusCreated, gin.H{
		"message": "Organization provisioned successfully",
		"org":     org,
	})
}

// system admin endpoint
func GetAllOrganizations(c *gin.Context) {
	queries := db.NewQueries(config.DB)

	orgs, err := queries.Public.Organization.WithContext(c).Find()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"organizations": orgs, "message": "Organizations retrieved successfully"})
}

// systemadmin endpoint
func GetOrganizationByID(c *gin.Context) {
	queries := db.NewQueries(config.DB)

	orgID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid organization ID"})
		return
	}

	org, err := queries.Public.Organization.WithContext(c).Where(queries.Public.Organization.ID.Eq(orgID)).First()
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Organization not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"organization": org, "message": "Organization retrieved successfully"})
}

// tenant middleware
func GetRespectiveOrganization(c *gin.Context) {
	queries := db.NewQueries(config.DB)

	tenantSchema := c.MustGet("tenantSchema").(string)

	org, err := queries.Public.Organization.WithContext(c).Where(queries.Public.Organization.Schema.Eq(tenantSchema)).First()
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Organization not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"organization": org, "message": "Organization retrieved successfully"})
}
