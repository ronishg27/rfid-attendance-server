package handlers

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/ronishg27/rfid_attendance/config"
	"github.com/ronishg27/rfid_attendance/internal/db"
	"github.com/ronishg27/rfid_attendance/internal/models/public"
	"github.com/ronishg27/rfid_attendance/utils"
	"gorm.io/gen"
	"gorm.io/gorm"
)

type OrgReq struct {
	Name       string `json:"name" binding:"required"`
	Email      string `json:"email" binding:"required,email"`
	SchemaName string `json:"schema_name" binding:"required"`
}

// system admin endpoint
func SRegisterOrganizationHandler(c *gin.Context) {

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
		Schema:      req.SchemaName,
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
func SGetAllOrganizations(c *gin.Context) {
	queries := db.NewQueries(config.DB)

	orgs, err := queries.Public.Organization.WithContext(c).Find()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"organizations": orgs, "message": "Organizations retrieved successfully"})
}

// systemadmin endpoint
func SGetOrganizationByID(c *gin.Context) {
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

func UpdateOrganizationHandler(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{"error": "Not implemented"})
}

func SDeleteOrganization(c *gin.Context) {
	// create tx: first delete schema, and then organization

	orgId := c.Param("id")
	queries := db.NewQueries(config.DB)
	oq := queries.Public.Organization

	// 1. find org by id
	org, err := oq.WithContext(c).Where(oq.ID.Eq(uuid.MustParse(orgId))).First()

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Organization not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var result gen.ResultInfo
	err = config.DB.Transaction(func(tx *gorm.DB) error {
		queriesTx := db.NewQueries(tx)
		oqTx := queriesTx.Public.Organization

		// 2. Drop tenant schema
		dropSQL := fmt.Sprintf("DROP SCHEMA IF EXISTS %q CASCADE", org.Schema)
		if err := tx.Exec(dropSQL).Error; err != nil {
			return err
		}

		// 3. delete org entry
		result, err = oqTx.WithContext(c).Where(oqTx.ID.Eq(org.ID)).Delete()
		if err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error(), "message": "Failed to delete organization"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Organization deleted successfully", "rows_affected": result.RowsAffected})
}
