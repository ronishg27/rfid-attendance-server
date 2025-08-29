package handlers

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/ronishg27/rfid_attendance/config"
	"github.com/ronishg27/rfid_attendance/internal/db"
	"github.com/ronishg27/rfid_attendance/internal/models/public"
	"github.com/ronishg27/rfid_attendance/utils"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type OrgAdminReq struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

// post api/organization/:org-id/admin; sysadmin handler
func SRegisterAdminHandler(c *gin.Context) {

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

	var admin *public.Admin
	err = config.DB.Transaction(func(tx *gorm.DB) error {
		q := db.NewQueries(tx)
		// find org based on org ID
		orgQ := q.Public.Organization

		org, err := orgQ.WithContext(c).
			Where(orgQ.ID.Eq(orgID)).
			First()

		if err != nil {
			return fmt.Errorf("organization not found: %w", err) // rollback
		}
		hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)

		if err != nil {
			return err // rollback
		}

		admin = &public.Admin{
			Name:           req.Name,
			Email:          req.Email,
			Password:       string(hashed),
			OrganizationID: &org.ID,
			Role:           public.OrgAdmin,
		}
		aq := q.Public.Admin
		if err := aq.WithContext(c).Save(admin); err != nil {
			return fmt.Errorf("failed to create admin: %w", err) // rollback
		}
		return nil
	})

	// handle final result
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error(), "message": "Transaction failed"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Org admin created successfully",
		"admin":   admin,
	})

}

// post api/auth/login
func AdminLoginHandler(c *gin.Context) {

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

// post api/auth/logout
func LogoutHandler(c *gin.Context) {
	c.SetCookie("auth_token", "", -1, "/", "", false, true)
	c.JSON(http.StatusOK, gin.H{"message": "logout successful",
		"user_id": c.GetString("user_id"),
	})
}
