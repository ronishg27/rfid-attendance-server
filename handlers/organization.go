package handlers

import (
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/ronishg27/rfid_attendance/internal/db"
	"github.com/ronishg27/rfid_attendance/internal/models/public"
	"github.com/ronishg27/rfid_attendance/repo"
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
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error(), "message": "Invalid organization payload", "status": false})
			return
		}
		// Normalize fields
		req.Name = strings.TrimSpace(req.Name)
		req.SchemaName = strings.TrimSpace(req.SchemaName)

		userId := utils.GetUserUuid(c)

		if userId == uuid.Nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"message": "Invalid user ID",
				"status":  false,
				"error":   "invalid user id",
			})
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
			// if dup, ok := utils.ParseUniqueConstraintError(err); ok {
			// 	c.JSON(http.StatusConflict, gin.H{
			// 		"message": dup.Message,
			// 		"field":   dup.Field,
			// 		"detail":  dup.Detail,
			// 		"status":  false,
			// 		"error":   dup.Error(),
			// 	})
			// 	return
			// }

			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error(), "message": "Failed to provision organization", "status": false})
			return
		}

		// later you can use tenantQ.Member.WithContext(c).Create(&tenant.Member{...})
		c.JSON(http.StatusCreated, gin.H{
			"message": "Organization provisioned successfully",
			"org":     org,
			"status":  true,
		})
	}
}

// system admin endpoint
func GetAllOrganizations(queries *db.Queries, orgRepo repo.OrganizationRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		log.Println("Fetching all organizations")
		orgs, err := orgRepo.GetAllOrganizations(c.Request.Context(), queries)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":   err.Error(),
				"message": "Failed to retrieve organizations",
				"status":  false})
			return
		}
		log.Println(orgs)
		log.Println(len(orgs))
		c.JSON(http.StatusOK, gin.H{
			"organizations": orgs,
			"message":       "Organizations retrieved successfully",
			"count":         len(orgs),
			"status":        true})
	}
}

// systemadmin endpoint
func GetOrganizationByID(queries *db.Queries, orgRepo repo.OrganizationRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		orgUUID := utils.GetOrgParam(c)

		org, err := orgRepo.GetOrganizationByID(c.Request.Context(), queries, orgUUID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{
				"message": "Organization not found",
				"error":   err.Error(),
				"status":  false})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"organization": org,
			"message":      "Organization retrieved successfully",
			"status":       true})
	}
}

// tenant middleware
func GetRespectiveOrganization(queries *db.Queries, orgRepo repo.OrganizationRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantSchema := c.MustGet("tenantSchema").(string)

		org, err := orgRepo.GetOrganizationBySchema(c.Request.Context(), queries, tenantSchema)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{
				"message": "Organization not found",
				"status":  false,
				"error":   err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"organization": org,
			"message":      "Organization retrieved successfully",
			"status":       true})
	}
}
func UpdateOrganizationHandler(queries *db.Queries, orgRepo repo.OrganizationRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		// orgID := c.Param("id") // assuming the org ID comes from the route: /organizations/:id
		orgID := utils.GetOrgParam(c)

		var orgReq OrgReq
		if err := c.ShouldBindJSON(&orgReq); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error(), "message": "Invalid organization payload", "status": false})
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
			c.JSON(http.StatusBadRequest, gin.H{"error": "no fields to update", "status": false, "message": "No fields to update"})
			return
		}

		oq := queries.Public.Organization
		res, err := orgRepo.UpdateOrganization(c.Request.Context(), queries, orgID, updateFields)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error(), "message": "Failed to update organization", "status": false})
			return
		}

		if res.RowsAffected == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "Organization not found", "message": "Organization not found", "status": false})
			return
		}

		// Fetch updated record
		updated, err := oq.WithContext(c).Where(oq.ID.Eq(orgID)).First()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to fetch updated organization", "error": err.Error(), "status": false})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Organization updated successfully", "organization": updated, "status": true})
	}
}

// system admin endpoint
func DeleteOrganization(queries *db.Queries, orgRepo repo.OrganizationRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		// orgId := c.Param("org_id")
		orgUUID := utils.GetOrgParam(c)
		if orgUUID == uuid.Nil {
			c.Abort()
			return
		}

		// 1. find org by id
		org, err := orgRepo.GetOrganizationByID(c.Request.Context(), queries, orgUUID)

		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				c.JSON(http.StatusNotFound, gin.H{"message": "Organization not found", "error": err.Error(), "status": false})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error(), "message": "Internal Server Error", "status": false})
			return
		}

		err = orgRepo.DeleteOrganization(c.Request.Context(), queries, org)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error(), "message": "Internal Server Error", "status": false})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Organization deleted successfully", "status": true})
	}
}

func GetAllOrgAdmins(queries *db.Queries, adminRepo repo.AdminRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID, ok := c.Get("tenantID")
		if !ok {
			c.JSON(http.StatusBadRequest, gin.H{"message": "Internal Server Error", "error": "Tenant ID not found in context", "status": false})
			return
		}

		tenantUUID, ok := tenantID.(uuid.UUID)
		if !ok {
			c.JSON(http.StatusBadRequest, gin.H{"message": "Internal Server Error", "error": "Tenant ID is not a valid UUID", "status": false})
			return
		}

		aq := queries.Public.Admin

		admins, err := aq.WithContext(c).Where(aq.OrganizationID.Eq(tenantUUID)).Find()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error(), "message": "Internal Server Error", "status": false})
			return
		}

		c.JSON(http.StatusOK, gin.H{"admins": admins, "message": "Organization admins retrieved successfully", "status": true})
	}
}
