package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/ronishg27/rfid_attendance/config"
	"github.com/ronishg27/rfid_attendance/internal/db"
	"github.com/ronishg27/rfid_attendance/internal/models/public"
	"github.com/ronishg27/rfid_attendance/utils"
	"golang.org/x/crypto/bcrypt"
)

type OrgAdminReq struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

// post api/organization/:org-id/admin; sysadmin handler
func RegisterOrgAdminHandler(c *gin.Context) {

	queries := db.NewQueries(config.DB)

	var req OrgAdminReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	orgIDstr := c.Param("org_id") // route: /organization/:org_id/admins
	orgID, err := uuid.Parse(orgIDstr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid organization ID"})
		return
	}
	// find org based on org ID
	orgQ := queries.Public.Organization
	org, err := orgQ.
		WithContext(c).
		Where(orgQ.ID.Eq(orgID)).
		First()

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "Organization not found", "error": err.Error()})
		return
	}

	// // switching schema
	// tenantQ, err := queries.Tenant(config.DB, org.Schema+" ,public")
	// if err != nil {
	// 	c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to switch tenant schema"})
	// 	return
	// }
	hashed, _ := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)

	admin := &public.Admin{
		Name:           req.Name,
		Email:          req.Email,
		Password:       string(hashed),
		OrganizationID: &org.ID,
	}

	aq := queries.Public.Admin
	err = aq.WithContext(c).Save(admin)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error(), "message": "Failed to register org admin"})
		return
	}

	// admin.Organization = *org // setting organization details
	// if err := tenantQ.Admin.WithContext(c).Create(admin); err != nil {
	// 	c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	// 	return
	// }

	// creating admin_org map
	// err = queries.Public.AdminOrganizationMapping.WithContext(c).Create()

	// token := utils.GenerateJWT(admin.ID, "org_admin")
	// c.SetCookie("auth_token", token, 3600, "/", "", false, true)
	c.JSON(http.StatusCreated, gin.H{
		"message": "Org admin created successfully",
		"admin":   admin,
	})

}

// post api/organization/admin
func AdminLoginHandler(c *gin.Context) {

	// todo: add tenant id to the header, and create the auth token and set it to the cookies
	var req struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required,min=6"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error(), "message": "Invalid request payload"})
		return
	}

	queries := db.NewQueries(config.DB)

	aq := queries.Public.Admin
	admin, err := aq.WithContext(c).
		Where(aq.Email.Eq(req.Email)).First()

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error(), "message": "Invalid Credentials"})
		return
	}

	// password check
	if err := bcrypt.CompareHashAndPassword([]byte(admin.Password), []byte(req.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid Credentials"})
		return
	}

	token := utils.GenerateJWT(admin.ID, admin.Role)
	c.SetCookie(
		"auth_token", // cookie name
		token,        // your JWT token
		3600,         // max age in seconds (e.g., 1 hour)
		"/",          // path
		"",           // domain (empty means current domain)
		true,         // secure (HTTPS only)
		true,         // HttpOnly (no JavaScript access)
	)

	// return if the admin is System Admin
	if admin.Role == public.SysAdmin {
		c.JSON(http.StatusOK, gin.H{"message": "login successful", "admin": admin})
		return
	}

	orgId := admin.OrganizationID
	// find organization schema
	oq := queries.Public.Organization
	org, err := oq.WithContext(c).
		Where(oq.ID.Eq(orgId)).First()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// setting schema to header
	orgSchema := org.Schema
	if orgSchema == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Organization schema not found"})
		return
	}
	c.Header("X-tenant-ID", orgSchema)

	c.JSON(http.StatusOK, gin.H{"message": "login successful", "admin": admin})
}

func OrgAdminLogoutHandler(c *gin.Context) {
	c.SetCookie("auth_token", "", -1, "/", "", false, true)
	c.JSON(http.StatusOK, gin.H{"message": "logout successful"})
}
