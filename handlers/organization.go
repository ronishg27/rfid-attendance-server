package handlers

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/ronishg27/rfid_attendance/internal/db"
	"github.com/ronishg27/rfid_attendance/internal/models/public"
	"github.com/ronishg27/rfid_attendance/utils"
	"gorm.io/gorm"
)

type OrgReq struct {
	Name       string `json:"name" binding:"required,orgname"`
	Email      string `json:"email" binding:"required,email"`
	SchemaName string `json:"schema_name" binding:"required"`
	Phone      string `json:"phone"`
	Address    string `json:"address"`
}

// system admin endpoint
func RegisterOrganizationHandler(queries *db.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req OrgReq
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		// Normalize fields
		req.Name = strings.TrimSpace(req.Name)
		req.SchemaName = strings.TrimSpace(req.SchemaName)

		userId := utils.GetUserUuid(c)

		if userId == uuid.Nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
			return
		}

		org := &public.Organization{
			Name:        req.Name,
			Email:       req.Email,
			Schema:      utils.SanitizeTenantName(req.SchemaName),
			CreatedById: &userId,
		}

		// ✅ Delegate schema creation + migration to ProvisionTenant
		if err := db.ProvisionTenant(queries, org, c); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		// later you can use tenantQ.Member.WithContext(c).Create(&tenant.Member{...})
		c.JSON(http.StatusCreated, gin.H{
			"message": "Organization provisioned successfully",
			"org":     org,
		})
	}
}

// system admin endpoint
func GetAllOrganizations(queries *db.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		oq := queries.Public.Organization
		var sp string

		queries.DB.Raw("SHOW search_path").Scan(&sp)
		log.Println("Current search_path:", sp)

		orgs, err := oq.WithContext(c).Find()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error(), "message": "Failed to retrieve organizations"})
			return
		}
		log.Println(orgs)
		log.Println(len(orgs))
		c.JSON(http.StatusOK, gin.H{"organizations": orgs, "message": "Organizations retrieved successfully", "count": len(orgs)})
	}
}

// systemadmin endpoint
func GetOrganizationByID(queries *db.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		orgUUID := utils.GetOrgParam(c)
		log.Println(orgUUID)
		oq := queries.Public.Organization
		org, err := oq.WithContext(c).Where(oq.ID.Eq(orgUUID)).First()
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Organization not found"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"organization": org, "message": "Organization retrieved successfully"})
	}
}

// tenant middleware
func GetRespectiveOrganization(queries *db.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantSchema := c.MustGet("tenantSchema").(string)

		org, err := queries.Public.Organization.WithContext(c).Where(queries.Public.Organization.Schema.Eq(tenantSchema)).First()
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Organization not found"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"organization": org, "message": "Organization retrieved successfully"})
	}
}
func UpdateOrganizationHandler(queries *db.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		// orgID := c.Param("id") // assuming the org ID comes from the route: /organizations/:id
		orgID := utils.GetOrgParam(c)

		var orgReq OrgReq
		if err := c.ShouldBindJSON(&orgReq); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Build update map only with non-empty values
		updateFields := map[string]interface{}{}
		if orgReq.Name != "" {
			updateFields["name"] = orgReq.Name
		}
		if orgReq.Email != "" {
			updateFields["email"] = orgReq.Email
		}
		if orgReq.SchemaName != "" {
			updateFields["schema"] = orgReq.SchemaName
		}
		if orgReq.Phone != "" {
			updateFields["phone"] = orgReq.Phone
		}
		if orgReq.Address != "" {
			updateFields["address"] = orgReq.Address
		}

		if len(updateFields) == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "no fields to update"})
			return
		}

		oq := queries.Public.Organization
		res, err := oq.WithContext(c).
			Where(oq.ID.Eq(orgID)).
			Updates(updateFields)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error(), "message": "Failed to update organization"})
			return
		}

		if res.RowsAffected == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "Organization not found", "message": "Organization not found"})
			return
		}

		// Fetch updated record
		updated, err := oq.WithContext(c).Where(oq.ID.Eq(orgID)).First()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to fetch updated organization", "error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Organization updated successfully", "organization": updated})
	}
}

// system admin endpoint
func DeleteOrganization(queries *db.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		// orgId := c.Param("org_id")
		orgUUID := utils.GetOrgParam(c)
		if orgUUID == uuid.Nil {
			c.Abort()
			return
		}

		// queries := db.NewQueries(config.DB)
		oq := queries.Public.Organization

		// 1. find org by id
		org, err := oq.WithContext(c).Where(oq.ID.Eq(orgUUID)).First()

		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				c.JSON(http.StatusNotFound, gin.H{"message": "Organization not found", "error": err.Error()})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error(), "message": "Failed to delete organization"})
			return
		}

		err = queries.DB.Transaction(func(tx *gorm.DB) error {
			queriesTx := db.NewQueries(tx)
			oqTx := queriesTx.Public.Organization

			// 2. Drop tenant schema
			dropSQL := fmt.Sprintf("DROP SCHEMA IF EXISTS %q CASCADE", org.Schema)
			if err := tx.Exec(dropSQL).Error; err != nil {
				return err
			}

			// 3. delete org entry
			_, err = oqTx.WithContext(c).Where(oqTx.ID.Eq(org.ID)).Delete()
			if err != nil {
				return err
			}

			return nil
		})

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error(), "message": "Failed to delete organization"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Organization deleted successfully"})
	}
}

func GetAllOrgAdmins(queries *db.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID, ok := c.Get("tenantID")
		if !ok {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid tenant ID"})
			return
		}

		tenantUUID, ok := tenantID.(uuid.UUID)
		if !ok {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid tenant ID"})
			return
		}

		aq := queries.Public.Admin

		admins, err := aq.WithContext(c).Where(aq.OrganizationID.Eq(tenantUUID)).Find()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error(), "message": "Failed to retrieve organization admins"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"admins": admins, "message": "Organization admins retrieved successfully"})
	}
}
